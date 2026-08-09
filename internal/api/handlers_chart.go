package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/shrimlum/panchang/internal/ashtakavarga"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/kundali"
	"github.com/shrimlum/panchang/internal/match"
	"github.com/shrimlum/panchang/internal/shadbala"
)

func (s *Server) handleKundali(w http.ResponseWriter, r *http.Request) {
	if s.Deps.Kundali == nil {
		writeErr(w, http.StatusServiceUnavailable, "kundali service not configured")
		return
	}
	body, bt, aya, err := decodeBirthBody(r)
	if err != nil {
		s.writeRequestErr(w, err)
		return
	}
	at, err := parseOptionalAt(body.At)
	if err != nil {
		s.writeRequestErr(w, err)
		return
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
	body, bt, aya, err := decodeBirthBody(r)
	if err != nil {
		s.writeRequestErr(w, err)
		return
	}
	at, err := parseOptionalAt(body.At)
	if err != nil {
		s.writeRequestErr(w, err)
		return
	}
	if at.IsZero() {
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
