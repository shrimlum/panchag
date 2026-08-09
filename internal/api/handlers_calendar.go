package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/shrimlum/panchang/internal/bs"
)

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
