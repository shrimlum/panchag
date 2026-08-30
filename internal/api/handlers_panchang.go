package api

import (
	"net/http"
	"time"

	"github.com/shrimlum/panchang/internal/festival"
	"github.com/shrimlum/panchang/internal/electional"
	"github.com/shrimlum/panchang/internal/muhurta"
	"github.com/shrimlum/panchang/internal/panchang"
	"github.com/shrimlum/panchang/internal/sankranti"
)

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
	lq, err := parseLocQuery(r)
	if err != nil {
		s.writeRequestErr(w, err)
		return
	}
	year, month, err := parseGregorianYearMonth(r)
	if err != nil {
		s.writeRequestErr(w, err)
		return
	}
	res, err := s.Deps.Festival.Month(r.Context(), festival.MonthRequest{
		Location: lq.Location,
		Year:     year,
		Month:    month,
		Ayanamsa: lq.Ayanamsa,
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
	birthNak, birthRashi := parseBirthAngaQuery(r)
	res, err := s.Deps.Muhurta.Daily(r.Context(), muhurta.DailyRequest{
		Location: lq.Location, Date: lq.Date, Ayanamsa: lq.Ayanamsa,
		BirthNakshatra: birthNak, BirthRashi: birthRashi,
	})
	if err != nil {
		s.writeCalcErr(w, "muhurta daily", err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleMuhurtaFor(w http.ResponseWriter, r *http.Request) {
	if s.Deps.Electional == nil {
		writeErr(w, http.StatusServiceUnavailable, "electional service not configured")
		return
	}
	lq, err := parseLocQuery(r)
	if err != nil {
		s.writeRequestErr(w, err)
		return
	}
	purpose := r.URL.Query().Get("purpose")
	if purpose == "" {
		writeErr(w, http.StatusBadRequest, "purpose required")
		return
	}
	birthNak, birthRashi := parseBirthAngaQuery(r)
	birthDate, err := parseBirthDateQuery(r)
	if err != nil {
		s.writeRequestErr(w, err)
		return
	}
	limit, err := parseLimitQuery(r, 1, 20, 0)
	if err != nil {
		s.writeRequestErr(w, err)
		return
	}
	res, err := s.Deps.Electional.For(r.Context(), electional.ForRequest{
		Location: lq.Location, Date: lq.Date, Ayanamsa: lq.Ayanamsa,
		Purpose: purpose, BirthNakshatra: birthNak, BirthRashi: birthRashi,
		BirthDate: birthDate, Limit: limit,
	})
	if err != nil {
		s.writeCalcErr(w, "muhurta for", err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleMuhurtaPurposes(w http.ResponseWriter, r *http.Request) {
	if s.Deps.Electional == nil {
		writeErr(w, http.StatusServiceUnavailable, "electional service not configured")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"purposes": s.Deps.Electional.Purposes(),
	})
}

func (s *Server) handleMuhurtaMonth(w http.ResponseWriter, r *http.Request) {
	if s.Deps.Electional == nil {
		writeErr(w, http.StatusServiceUnavailable, "electional service not configured")
		return
	}
	lq, err := parseLocQuery(r)
	if err != nil {
		s.writeRequestErr(w, err)
		return
	}
	year, month, err := parseGregorianYearMonth(r)
	if err != nil {
		s.writeRequestErr(w, err)
		return
	}
	purpose := r.URL.Query().Get("purpose")
	if purpose == "" {
		writeErr(w, http.StatusBadRequest, "purpose required")
		return
	}
	birthNak, birthRashi := parseBirthAngaQuery(r)
	birthDate, err := parseBirthDateQuery(r)
	if err != nil {
		s.writeRequestErr(w, err)
		return
	}
	limit, err := parseLimitQuery(r, 1, 31, 0)
	if err != nil {
		s.writeRequestErr(w, err)
		return
	}
	res, err := s.Deps.Electional.Month(r.Context(), electional.MonthRequest{
		Location: lq.Location, Year: year, Month: int(month), Ayanamsa: lq.Ayanamsa,
		Purpose: purpose, BirthNakshatra: birthNak, BirthRashi: birthRashi,
		BirthDate: birthDate, Limit: limit,
	})
	if err != nil {
		s.writeCalcErr(w, "muhurta month", err)
		return
	}
	writeJSON(w, http.StatusOK, res)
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
	fromStr := r.URL.Query().Get("from")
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
	aya, err := parseAyanamsaQuery(r)
	if err != nil {
		s.writeRequestErr(w, err)
		return
	}
	ev, err := sk.NextIngress(r.Context(), from, aya)
	if err != nil {
		s.writeCalcErr(w, "handler", err)
		return
	}
	writeJSON(w, http.StatusOK, ev)
}
