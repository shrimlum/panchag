package api

import (
	"net/http"
	"time"

	"github.com/shrimlum/panchang/internal/eclipse"
	"github.com/shrimlum/panchang/internal/planets"
)

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	if s.Deps.Planets == nil {
		writeErr(w, http.StatusServiceUnavailable, "events service not configured")
		return
	}
	from, to, fromStr, toStr, err := parseDateRange(r)
	if err != nil {
		s.writeRequestErr(w, err)
		return
	}
	aya, err := parseAyanamsaQuery(r)
	if err != nil {
		s.writeRequestErr(w, err)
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

func (s *Server) handleEclipses(w http.ResponseWriter, r *http.Request) {
	if s.Deps.Eclipse == nil {
		writeErr(w, http.StatusServiceUnavailable, "eclipse service not configured")
		return
	}
	from, to, fromStr, toStr, err := parseDateRange(r)
	if err != nil {
		s.writeRequestErr(w, err)
		return
	}
	aya, err := parseAyanamsaQuery(r)
	if err != nil {
		s.writeRequestErr(w, err)
		return
	}
	if err := validateDateRange(from, to, s.Opts.MaxRangeDays); err != nil {
		s.writeRequestErr(w, err)
		return
	}
	loc, _, err := parseOptionalLocQuery(r)
	if err != nil {
		s.writeRequestErr(w, err)
		return
	}
	visibleOnly := parseBoolQuery(r, "visible_only")
	list, err := s.Deps.Eclipse.Find(r.Context(), eclipse.FindRequest{
		From: from, To: to.Add(24*time.Hour - time.Second), Ayanamsa: aya,
		Location: loc, VisibleOnly: visibleOnly,
	})
	if err != nil {
		s.writeCalcErr(w, "eclipses", err)
		return
	}
	resp := map[string]any{"from": fromStr, "to": toStr, "eclipses": list}
	if loc != nil {
		resp["location"] = map[string]any{
			"lat": loc.Latitude, "lon": loc.Longitude, "timezone": loc.Timezone,
		}
	}
	writeJSON(w, http.StatusOK, resp)
}
