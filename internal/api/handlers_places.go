package api

import (
	"net/http"
	"strconv"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/places"
)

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
	if s.Deps.Timezone == nil {
		writeErr(w, http.StatusServiceUnavailable, "timezone lookup not configured")
		return
	}
	lat, err1 := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lon, err2 := strconv.ParseFloat(r.URL.Query().Get("lon"), 64)
	if err1 != nil || err2 != nil {
		s.writeRequestErr(w, errString("lat and lon required (float)"))
		return
	}
	if err := ephemeris.ValidateLocation(domain.Location{Latitude: lat, Longitude: lon}); err != nil {
		s.writeRequestErr(w, err)
		return
	}
	tz, err := s.Deps.Timezone.Lookup(lat, lon)
	if err != nil {
		writeErr(w, http.StatusNotFound, "timezone not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"lat": lat, "lon": lon, "timezone": tz,
	})
}
