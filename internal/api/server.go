// Package api exposes HTTP handlers for the panchang service.
package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/shrimlum/panchang/internal/ashtakavarga"
	"github.com/shrimlum/panchang/internal/bs"
	"github.com/shrimlum/panchang/internal/cache"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/eclipse"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/festival"
	"github.com/shrimlum/panchang/internal/kundali"
	"github.com/shrimlum/panchang/internal/match"
	"github.com/shrimlum/panchang/internal/muhurta"
	"github.com/shrimlum/panchang/internal/panchang"
	"github.com/shrimlum/panchang/internal/places"
	"github.com/shrimlum/panchang/internal/planets"
	"github.com/shrimlum/panchang/internal/sankranti"
	"github.com/shrimlum/panchang/internal/shadbala"
)

// Deps aggregates application services for HTTP wiring.
type Deps struct {
	Panchang  *panchang.Service
	Festival  *festival.Service
	Muhurta   *muhurta.Service
	Planets   *planets.Service
	Sankranti *sankranti.Service
	BS        *bs.Service
	Eclipse   *eclipse.Service
	Kundali   *kundali.Service
	Places    *places.Service
	Shadbala  *shadbala.Service
	Eph       ephemeris.Ephemeris // for ashtakavarga / match moon lookup
	Cache     *cache.TTL          // optional GET response cache
	Opts      Options
}

// Server wires HTTP routes to application services.
type Server struct {
	Deps    Deps
	Opts    Options
	Mux     *http.ServeMux
	Handler http.Handler // Mux wrapped with policy middleware (+ optional cache)
}

// NewServer constructs routes.
func NewServer(d Deps) *Server {
	s := &Server{Deps: d, Opts: d.Opts, Mux: http.NewServeMux()}
	if s.Opts.Logger == nil {
		s.Opts.Logger = slog.Default()
	}
	if s.Opts.MaxRangeDays <= 0 {
		s.Opts.MaxRangeDays = 366
	}
	s.Mux.HandleFunc("GET /health", s.handleLive)
	s.Mux.HandleFunc("GET /live", s.handleLive)
	s.Mux.HandleFunc("GET /ready", s.handleReady)
	s.Mux.HandleFunc("GET /v1/license", s.handleLicense)
	s.Mux.HandleFunc("GET /v1/panchang/daily", s.handleDailyPanchang)
	s.Mux.HandleFunc("GET /v1/festivals", s.handleFestivalsDay)
	s.Mux.HandleFunc("GET /v1/festivals/month", s.handleFestivalsMonth)
	s.Mux.HandleFunc("GET /v1/muhurta/daily", s.handleMuhurtaDaily)
	s.Mux.HandleFunc("GET /v1/events", s.handleEvents)
	s.Mux.HandleFunc("GET /v1/sankranti", s.handleSankranti)
	s.Mux.HandleFunc("GET /v1/calendar/ad-to-bs", s.handleAdToBS)
	s.Mux.HandleFunc("GET /v1/calendar/bs-to-ad", s.handleBSToAD)
	s.Mux.HandleFunc("GET /v1/calendar/bs/year", s.handleBSYear)
	s.Mux.HandleFunc("GET /v1/calendar/bs/month", s.handleBSMonth)
	s.Mux.HandleFunc("GET /v1/calendar/bs-adjustments", s.handleBSAdjustments)
	s.Mux.HandleFunc("GET /v1/eclipses", s.handleEclipses)
	s.Mux.HandleFunc("POST /v1/kundali", s.handleKundali)
	s.Mux.HandleFunc("POST /v1/dasha/vimshottari", s.handleVimshottari)
	s.Mux.HandleFunc("GET /v1/places/search", s.handlePlacesSearch)
	s.Mux.HandleFunc("GET /v1/places/timezone", s.handlePlacesTimezone)
	s.Mux.HandleFunc("POST /v1/shadbala", s.handleShadbala)
	s.Mux.HandleFunc("POST /v1/ashtakavarga", s.handleAshtakavarga)
	s.Mux.HandleFunc("POST /v1/match", s.handleMatch)
	inner := http.Handler(s.Mux)
	if d.Cache != nil {
		inner = d.Cache.Middleware(inner)
	}
	s.Handler = s.wrap(inner)
	return s
}

func (s *Server) handleLive(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleReady(w http.ResponseWriter, _ *http.Request) {
	if s.Opts.Ready != nil {
		if err := s.Opts.Ready(); err != nil {
			writeErr(w, http.StatusServiceUnavailable, "not ready")
			s.Opts.Logger.Warn("ready check failed", "err", err.Error())
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (s *Server) handlePlacesSearch(w http.ResponseWriter, r *http.Request) {
	if s.Deps.Places == nil {
		writeErr(w, http.StatusServiceUnavailable, "places service not configured")
		return
	}
	q := r.URL.Query().Get("q")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	out, err := s.Deps.Places.Search(r.Context(), places.SearchRequest{Query: q, Limit: limit})
	if err != nil {
		if _, ok := clientMessage(err); ok {
			s.writeRequestErr(w, err)
			return
		}
		writeErr(w, http.StatusBadGateway, "places upstream error")
		s.logInternal("places search", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"results": out})
}

func (s *Server) handlePlacesTimezone(w http.ResponseWriter, r *http.Request) {
	if s.Deps.Places == nil || s.Deps.Places.Timezone == nil {
		writeErr(w, http.StatusServiceUnavailable, "timezone lookup not configured")
		return
	}
	lat, err1 := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lon, err2 := strconv.ParseFloat(r.URL.Query().Get("lon"), 64)
	if err1 != nil || err2 != nil {
		writeErr(w, http.StatusBadRequest, "lat and lon required (float)")
		return
	}
	tz, err := s.Deps.Places.Timezone.Lookup(lat, lon)
	if err != nil {
		writeErr(w, http.StatusNotFound, "timezone not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"lat": lat, "lon": lon, "timezone": tz,
	})
}

func (s *Server) handleLicense(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"license": "AGPL-3.0",
		"notice":  "This network service uses Swiss Ephemeris under AGPL-3.0. Corresponding source is available in the public repository.",
		"source":  "https://github.com/shrimlum/panchang",
	})
}

type locQuery struct {
	Location domain.Location
	Date     time.Time
	Ayanamsa ephemeris.Ayanamsa
}

func parseLocQuery(r *http.Request) (locQuery, error) {
	q := r.URL.Query()
	lat, err := strconv.ParseFloat(q.Get("lat"), 64)
	if err != nil {
		return locQuery{}, errString("lat required (float)")
	}
	lon, err := strconv.ParseFloat(q.Get("lon"), 64)
	if err != nil {
		return locQuery{}, errString("lon required (float)")
	}
	tz := q.Get("tz")
	if tz == "" {
		tz = "UTC"
	}
	dateStr := q.Get("date")
	var date time.Time
	if dateStr == "" {
		date = time.Now().UTC()
	} else {
		date, err = time.Parse("2006-01-02", dateStr)
		if err != nil {
			return locQuery{}, errString("date must be YYYY-MM-DD")
		}
	}
	aya, err := ephemeris.ParseAyanamsa(q.Get("ayanamsa"))
	if err != nil {
		return locQuery{}, errString("unsupported ayanamsa")
	}
	alt, _ := strconv.ParseFloat(q.Get("alt"), 64)
	return locQuery{
		Location: domain.Location{Latitude: lat, Longitude: lon, Altitude: alt, Timezone: tz},
		Date:     date,
		Ayanamsa: aya,
	}, nil
}

type errString string

func (e errString) Error() string { return string(e) }

func (s *Server) handleDailyPanchang(w http.ResponseWriter, r *http.Request) {
	lq, err := parseLocQuery(r)
	if err != nil {
		s.writeRequestErr(w, err)
		return
	}
	res, err := s.Deps.Panchang.Daily(r.Context(), panchang.DailyRequest{
		Location: lq.Location, Date: lq.Date, Ayanamsa: lq.Ayanamsa,
	})
	if err != nil {
		s.writeCalcErr(w, "daily panchang", err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleFestivalsDay(w http.ResponseWriter, r *http.Request) {
	if s.Deps.Festival == nil {
		writeErr(w, http.StatusServiceUnavailable, "festival service not configured")
		return
	}
	lq, err := parseLocQuery(r)
	if err != nil {
		s.writeRequestErr(w, err)
		return
	}
	res, err := s.Deps.Festival.Day(r.Context(), festival.DayRequest{
		Location: lq.Location, Date: lq.Date, Ayanamsa: lq.Ayanamsa,
	})
	if err != nil {
		s.writeCalcErr(w, "festivals day", err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleFestivalsMonth(w http.ResponseWriter, r *http.Request) {
	if s.Deps.Festival == nil {
		writeErr(w, http.StatusServiceUnavailable, "festival service not configured")
		return
	}
	q := r.URL.Query()
	lat, err := strconv.ParseFloat(q.Get("lat"), 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "lat required (float)")
		return
	}
	lon, err := strconv.ParseFloat(q.Get("lon"), 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "lon required (float)")
		return
	}
	tz := q.Get("tz")
	if tz == "" {
		tz = "UTC"
	}
	year, err := strconv.Atoi(q.Get("year"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "year required")
		return
	}
	month, err := strconv.Atoi(q.Get("month"))
	if err != nil || month < 1 || month > 12 {
		writeErr(w, http.StatusBadRequest, "month required (1-12)")
		return
	}
	aya, err := ephemeris.ParseAyanamsa(q.Get("ayanamsa"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "unsupported ayanamsa")
		return
	}
	alt, _ := strconv.ParseFloat(q.Get("alt"), 64)
	res, err := s.Deps.Festival.Month(r.Context(), festival.MonthRequest{
		Location: domain.Location{Latitude: lat, Longitude: lon, Altitude: alt, Timezone: tz},
		Year:     year,
		Month:    time.Month(month),
		Ayanamsa: aya,
	})
	if err != nil {
		s.writeCalcErr(w, "festivals month", err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleMuhurtaDaily(w http.ResponseWriter, r *http.Request) {
	if s.Deps.Muhurta == nil {
		writeErr(w, http.StatusServiceUnavailable, "muhurta service not configured")
		return
	}
	lq, err := parseLocQuery(r)
	if err != nil {
		s.writeRequestErr(w, err)
		return
	}
	res, err := s.Deps.Muhurta.Daily(r.Context(), muhurta.DailyRequest{
		Location: lq.Location, Date: lq.Date, Ayanamsa: lq.Ayanamsa,
	})
	if err != nil {
		s.writeCalcErr(w, "muhurta daily", err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	if s.Deps.Planets == nil {
		writeErr(w, http.StatusServiceUnavailable, "events service not configured")
		return
	}
	q := r.URL.Query()
	fromStr := q.Get("from")
	toStr := q.Get("to")
	if fromStr == "" || toStr == "" {
		writeErr(w, http.StatusBadRequest, "from and to required (YYYY-MM-DD)")
		return
	}
	from, err := time.Parse("2006-01-02", fromStr)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "from must be YYYY-MM-DD")
		return
	}
	to, err := time.Parse("2006-01-02", toStr)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "to must be YYYY-MM-DD")
		return
	}
	aya, err := ephemeris.ParseAyanamsa(q.Get("ayanamsa"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "unsupported ayanamsa")
		return
	}
	if err := validateDateRange(from, to, s.Opts.MaxRangeDays); err != nil {
		s.writeRequestErr(w, err)
		return
	}
	evs, err := s.Deps.Planets.Events(r.Context(), planets.RangeRequest{
		From: from, To: to.Add(24*time.Hour - time.Second), Ayanamsa: aya,
	})
	if err != nil {
		s.writeCalcErr(w, "events", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"from": fromStr, "to": toStr, "events": evs})
}

func (s *Server) handleSankranti(w http.ResponseWriter, r *http.Request) {
	sk := s.Deps.Sankranti
	if sk == nil && s.Deps.Eph != nil {
		sk = &sankranti.Service{Eph: s.Deps.Eph}
	}
	if sk == nil {
		writeErr(w, http.StatusServiceUnavailable, "sankranti service not configured")
		return
	}
	q := r.URL.Query()
	fromStr := q.Get("from")
	var from time.Time
	var err error
	if fromStr == "" {
		from = time.Now().UTC()
	} else {
		from, err = time.Parse("2006-01-02", fromStr)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "from must be YYYY-MM-DD")
			return
		}
	}
	aya, err := ephemeris.ParseAyanamsa(q.Get("ayanamsa"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "unsupported ayanamsa")
		return
	}
	ev, err := sk.NextIngress(r.Context(), from, aya)
	if err != nil {
		s.writeCalcErr(w, "handler", err)
		return
	}
	writeJSON(w, http.StatusOK, ev)
}

func (s *Server) handleAdToBS(w http.ResponseWriter, r *http.Request) {
	if s.Deps.BS == nil {
		writeErr(w, http.StatusServiceUnavailable, "bs calendar not configured")
		return
	}
	dateStr := r.URL.Query().Get("date")
	if dateStr == "" {
		writeErr(w, http.StatusBadRequest, "date=YYYY-MM-DD required")
		return
	}
	ad, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "date must be YYYY-MM-DD")
		return
	}
	bsDate, err := s.Deps.BS.FromAD(ad)
	if err != nil {
		s.writeRequestErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ad": dateStr,
		"bs": bsDate,
	})
}

func (s *Server) handleBSToAD(w http.ResponseWriter, r *http.Request) {
	if s.Deps.BS == nil {
		writeErr(w, http.StatusServiceUnavailable, "bs calendar not configured")
		return
	}
	bsStr := r.URL.Query().Get("bs")
	if bsStr == "" {
		writeErr(w, http.StatusBadRequest, "bs=YYYY-MM-DD required (Bikram Sambat)")
		return
	}
	t, err := time.Parse("2006-01-02", bsStr)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "bs must be YYYY-MM-DD")
		return
	}
	ad, err := s.Deps.BS.ToAD(bs.Date{Year: t.Year(), Month: int(t.Month()), Day: t.Day()})
	if err != nil {
		s.writeRequestErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"bs": bsStr,
		"ad": ad.Format("2006-01-02"),
	})
}

func (s *Server) handleBSYear(w http.ResponseWriter, r *http.Request) {
	if s.Deps.BS == nil {
		writeErr(w, http.StatusServiceUnavailable, "bs calendar not configured")
		return
	}
	year, err := strconv.Atoi(r.URL.Query().Get("year"))
	if err != nil || year < 1 {
		writeErr(w, http.StatusBadRequest, "year=BS_YEAR required")
		return
	}
	view, err := s.Deps.BS.YearOverview(year)
	if err != nil {
		s.writeRequestErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) handleBSMonth(w http.ResponseWriter, r *http.Request) {
	if s.Deps.BS == nil {
		writeErr(w, http.StatusServiceUnavailable, "bs calendar not configured")
		return
	}
	q := r.URL.Query()
	year, err := strconv.Atoi(q.Get("year"))
	if err != nil || year < 1 {
		writeErr(w, http.StatusBadRequest, "year=BS_YEAR required")
		return
	}
	month, err := strconv.Atoi(q.Get("month"))
	if err != nil || month < 1 || month > 12 {
		writeErr(w, http.StatusBadRequest, "month=1..12 required (Baisakh=1 … Chaitra=12)")
		return
	}
	view, err := s.Deps.BS.MonthGrid(year, month)
	if err != nil {
		s.writeRequestErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) handleBSAdjustments(w http.ResponseWriter, r *http.Request) {
	if s.Deps.BS == nil {
		writeErr(w, http.StatusServiceUnavailable, "bs calendar not configured")
		return
	}
	book := s.Deps.BS.Adjustments()
	if book == nil {
		writeErr(w, http.StatusServiceUnavailable, "bs adjustments not available (need generated + civil tables)")
		return
	}
	y, nz, p, m, o := book.SummaryStats()
	detail := r.URL.Query().Get("detail") == "1" || r.URL.Query().Get("detail") == "true"
	out := map[string]any{
		"scheme":          book.Scheme,
		"description":     book.Description,
		"years":           y,
		"nonzero_months":  nz,
		"delta_plus_1":    p,
		"delta_minus_1":   m,
		"delta_other":     o,
		"conversion_note": "AD↔BS conversion uses civil tables; adjustments are for pattern study",
	}
	if detail {
		out["years_detail"] = book.Years
		out["months_nonzero"] = book.Months
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleEclipses(w http.ResponseWriter, r *http.Request) {
	if s.Deps.Eclipse == nil {
		writeErr(w, http.StatusServiceUnavailable, "eclipse service not configured")
		return
	}
	q := r.URL.Query()
	fromStr := q.Get("from")
	toStr := q.Get("to")
	if fromStr == "" || toStr == "" {
		writeErr(w, http.StatusBadRequest, "from and to required (YYYY-MM-DD)")
		return
	}
	from, err := time.Parse("2006-01-02", fromStr)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "from must be YYYY-MM-DD")
		return
	}
	to, err := time.Parse("2006-01-02", toStr)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "to must be YYYY-MM-DD")
		return
	}
	aya, err := ephemeris.ParseAyanamsa(q.Get("ayanamsa"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "unsupported ayanamsa")
		return
	}
	if err := validateDateRange(from, to, s.Opts.MaxRangeDays); err != nil {
		s.writeRequestErr(w, err)
		return
	}
	list, err := s.Deps.Eclipse.Find(r.Context(), eclipse.FindRequest{
		From: from, To: to.Add(24*time.Hour - time.Second), Ayanamsa: aya,
	})
	if err != nil {
		s.writeCalcErr(w, "eclipses", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"from": fromStr, "to": toStr, "eclipses": list})
}

type kundaliBody struct {
	Lat           float64 `json:"lat"`
	Lon           float64 `json:"lon"`
	Alt           float64 `json:"alt"`
	Tz            string  `json:"tz"`
	BirthTime     string  `json:"birth_time"` // RFC3339
	Ayanamsa      string  `json:"ayanamsa"`
	At            string  `json:"at"` // optional RFC3339 for dasha
	IncludeVargas bool    `json:"include_vargas"`
	IncludeDasha  bool    `json:"include_dasha"`
}

func (s *Server) handleKundali(w http.ResponseWriter, r *http.Request) {
	if s.Deps.Kundali == nil {
		writeErr(w, http.StatusServiceUnavailable, "kundali service not configured")
		return
	}
	var body kundaliBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if body.Tz == "" {
		body.Tz = "UTC"
	}
	bt, err := time.Parse(time.RFC3339, body.BirthTime)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "birth_time must be RFC3339")
		return
	}
	aya, err := ephemeris.ParseAyanamsa(body.Ayanamsa)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "unsupported ayanamsa")
		return
	}
	var at time.Time
	if body.At != "" {
		at, err = time.Parse(time.RFC3339, body.At)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "at must be RFC3339")
			return
		}
	}
	res, err := s.Deps.Kundali.Cast(r.Context(), kundali.Request{
		Location: domain.Location{
			Latitude: body.Lat, Longitude: body.Lon, Altitude: body.Alt, Timezone: body.Tz,
		},
		BirthTime:     bt,
		Ayanamsa:      aya,
		At:            at,
		IncludeVargas: body.IncludeVargas,
		IncludeDasha:  body.IncludeDasha,
	})
	if err != nil {
		s.writeCalcErr(w, "handler", err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleVimshottari(w http.ResponseWriter, r *http.Request) {
	// Same birth payload; always returns dasha (and minimal chart fields via Cast).
	if s.Deps.Kundali == nil {
		writeErr(w, http.StatusServiceUnavailable, "kundali service not configured")
		return
	}
	var body kundaliBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if body.Tz == "" {
		body.Tz = "UTC"
	}
	bt, err := time.Parse(time.RFC3339, body.BirthTime)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "birth_time must be RFC3339")
		return
	}
	aya, err := ephemeris.ParseAyanamsa(body.Ayanamsa)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "unsupported ayanamsa")
		return
	}
	var at time.Time
	if body.At != "" {
		at, err = time.Parse(time.RFC3339, body.At)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "at must be RFC3339")
			return
		}
	} else {
		at = time.Now().UTC()
	}
	res, err := s.Deps.Kundali.Cast(r.Context(), kundali.Request{
		Location: domain.Location{
			Latitude: body.Lat, Longitude: body.Lon, Altitude: body.Alt, Timezone: body.Tz,
		},
		BirthTime: bt, Ayanamsa: aya, At: at, IncludeDasha: true,
	})
	if err != nil {
		s.writeCalcErr(w, "handler", err)
		return
	}
	writeJSON(w, http.StatusOK, res.Dasha)
}

func (s *Server) handleShadbala(w http.ResponseWriter, r *http.Request) {
	if s.Deps.Shadbala == nil {
		writeErr(w, http.StatusServiceUnavailable, "shadbala service not configured")
		return
	}
	body, bt, aya, err := decodeBirthBody(r)
	if err != nil {
		s.writeRequestErr(w, err)
		return
	}
	res, err := s.Deps.Shadbala.Compute(r.Context(), shadbala.Request{
		Location: domain.Location{
			Latitude: body.Lat, Longitude: body.Lon, Altitude: body.Alt, Timezone: body.Tz,
		},
		BirthTime: bt, Ayanamsa: aya,
	})
	if err != nil {
		s.writeCalcErr(w, "handler", err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleAshtakavarga(w http.ResponseWriter, r *http.Request) {
	if s.Deps.Kundali == nil {
		writeErr(w, http.StatusServiceUnavailable, "kundali service not configured")
		return
	}
	body, bt, aya, err := decodeBirthBody(r)
	if err != nil {
		s.writeRequestErr(w, err)
		return
	}
	chart, err := s.Deps.Kundali.Cast(r.Context(), kundali.Request{
		Location: domain.Location{
			Latitude: body.Lat, Longitude: body.Lon, Altitude: body.Alt, Timezone: body.Tz,
		},
		BirthTime: bt, Ayanamsa: aya,
	})
	if err != nil {
		s.writeCalcErr(w, "handler", err)
		return
	}
	pos := make([]ephemeris.Position, 0, len(chart.Planets))
	for _, p := range chart.Planets {
		pos = append(pos, ephemeris.Position{
			Body: bodyFromName(p.Name), Longitude: p.Longitude, Speed: p.Speed, Retrograde: p.Retrograde,
		})
	}
	res, err := ashtakavarga.Compute(pos, chart.Lagna)
	if err != nil {
		s.writeCalcErr(w, "handler", err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

type matchBody struct {
	Boy  kundaliBody `json:"boy"`
	Girl kundaliBody `json:"girl"`
}

func (s *Server) handleMatch(w http.ResponseWriter, r *http.Request) {
	if s.Deps.Kundali == nil {
		writeErr(w, http.StatusServiceUnavailable, "kundali service not configured")
		return
	}
	var body matchBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	boyMoon, err := s.moonLon(r, body.Boy)
	if err != nil {
		s.writeMatchPartyErr(w, "boy", err)
		return
	}
	girlMoon, err := s.moonLon(r, body.Girl)
	if err != nil {
		s.writeMatchPartyErr(w, "girl", err)
		return
	}
	res, err := match.FromMoonLongitudes(boyMoon, girlMoon)
	if err != nil {
		s.writeCalcErr(w, "match", err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) writeMatchPartyErr(w http.ResponseWriter, party string, err error) {
	if msg, ok := clientMessage(err); ok {
		writeErr(w, http.StatusBadRequest, party+": "+msg)
		return
	}
	if msg, ok := calcClientMessage(err); ok {
		writeErr(w, http.StatusBadRequest, party+": "+msg)
		return
	}
	writeErr(w, http.StatusInternalServerError, "internal error")
	s.logInternal("match "+party, err)
}

func (s *Server) moonLon(r *http.Request, body kundaliBody) (float64, error) {
	if body.Tz == "" {
		body.Tz = "UTC"
	}
	bt, err := time.Parse(time.RFC3339, body.BirthTime)
	if err != nil {
		return 0, errString("birth_time must be RFC3339")
	}
	aya, err := ephemeris.ParseAyanamsa(body.Ayanamsa)
	if err != nil {
		return 0, errString("unsupported ayanamsa")
	}
	chart, err := s.Deps.Kundali.Cast(r.Context(), kundali.Request{
		Location: domain.Location{
			Latitude: body.Lat, Longitude: body.Lon, Altitude: body.Alt, Timezone: body.Tz,
		},
		BirthTime: bt, Ayanamsa: aya,
	})
	if err != nil {
		return 0, err
	}
	for _, p := range chart.Planets {
		if p.Name == "Moon" {
			return p.Longitude, nil
		}
	}
	return 0, errString("moon not found")
}

func decodeBirthBody(r *http.Request) (kundaliBody, time.Time, ephemeris.Ayanamsa, error) {
	var body kundaliBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return body, time.Time{}, 0, errString("invalid JSON body")
	}
	if body.Tz == "" {
		body.Tz = "UTC"
	}
	bt, err := time.Parse(time.RFC3339, body.BirthTime)
	if err != nil {
		return body, time.Time{}, 0, errString("birth_time must be RFC3339")
	}
	aya, err := ephemeris.ParseAyanamsa(body.Ayanamsa)
	if err != nil {
		return body, time.Time{}, 0, errString("unsupported ayanamsa")
	}
	return body, bt, aya, nil
}

func bodyFromName(name string) ephemeris.Body {
	switch name {
	case "Sun":
		return ephemeris.Sun
	case "Moon":
		return ephemeris.Moon
	case "Mars":
		return ephemeris.Mars
	case "Mercury":
		return ephemeris.Mercury
	case "Jupiter":
		return ephemeris.Jupiter
	case "Venus":
		return ephemeris.Venus
	case "Saturn":
		return ephemeris.Saturn
	case "Rahu":
		return ephemeris.Rahu
	case "Ketu":
		return ephemeris.Ketu
	default:
		return ephemeris.Sun
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func (s *Server) logInternal(op string, err error) {
	log := s.Opts.Logger
	if log == nil {
		log = slog.Default()
	}
	log.Error(op, "err", err.Error())
}

func validateDateRange(from, to time.Time, maxDays int) error {
	if to.Before(from) {
		return errString("to must be on or after from")
	}
	if maxDays <= 0 {
		maxDays = 366
	}
	// Inclusive calendar span: from..to counts as (to-from)+1 days.
	span := int(to.Sub(from).Hours()/24) + 1
	if span > maxDays {
		return errString("date range exceeds maximum of " + strconv.Itoa(maxDays) + " days")
	}
	return nil
}
