package api

import (
	"net/http"
	"strconv"

	"github.com/shrimlum/panchang/internal/season"
)

func (s *Server) handleSeasons(w http.ResponseWriter, r *http.Request) {
	if s.Deps.Season == nil {
		writeErr(w, http.StatusServiceUnavailable, "seasons service not configured")
		return
	}
	year, err := strconv.Atoi(r.URL.Query().Get("year"))
	if err != nil || year < 1 || year > 9999 {
		s.writeRequestErr(w, errString("year required (1-9999)"))
		return
	}
	tz := r.URL.Query().Get("tz")
	res, err := s.Deps.Season.ForYear(r.Context(), season.YearRequest{Year: year, TZ: tz})
	if err != nil {
		s.writeCalcErr(w, "seasons", err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}
