package api

import (
	"net/http"
	"strconv"

	"github.com/shrimlum/panchang/internal/rashifal"
)

func (s *Server) handleRashifalDaily(w http.ResponseWriter, r *http.Request) {
	s.handleRashifal(w, r, rashifal.PeriodDay)
}

func (s *Server) handleRashifalWeekly(w http.ResponseWriter, r *http.Request) {
	s.handleRashifal(w, r, rashifal.PeriodWeek)
}

func (s *Server) handleRashifalMonthly(w http.ResponseWriter, r *http.Request) {
	s.handleRashifal(w, r, rashifal.PeriodMonth)
}

func (s *Server) handleRashifalYearly(w http.ResponseWriter, r *http.Request) {
	s.handleRashifal(w, r, rashifal.PeriodYear)
}

func (s *Server) handleRashifal(w http.ResponseWriter, r *http.Request, kind rashifal.PeriodKind) {
	if s.Deps.Rashifal == nil {
		writeErr(w, http.StatusServiceUnavailable, "rashifal unavailable")
		return
	}
	req, err := parseRashifalRequest(r, kind)
	if err != nil {
		s.writeRequestErr(w, err)
		return
	}
	var res *rashifal.Result
	switch kind {
	case rashifal.PeriodDay:
		res, err = s.Deps.Rashifal.Daily(r.Context(), req)
	case rashifal.PeriodWeek:
		res, err = s.Deps.Rashifal.Weekly(r.Context(), req)
	case rashifal.PeriodMonth:
		res, err = s.Deps.Rashifal.Monthly(r.Context(), req)
	case rashifal.PeriodYear:
		res, err = s.Deps.Rashifal.Yearly(r.Context(), req)
	default:
		writeErr(w, http.StatusBadRequest, "unknown period")
		return
	}
	if err != nil {
		s.writeCalcErr(w, "rashifal", err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func parseRashifalRequest(r *http.Request, kind rashifal.PeriodKind) (rashifal.Request, error) {
	lq, err := parseLocQuery(r)
	if err != nil {
		return rashifal.Request{}, err
	}
	filter, err := parseOptionalRashiFilter(r)
	if err != nil {
		return rashifal.Request{}, err
	}
	req := rashifal.Request{
		Location: lq.Location,
		Ayanamsa: lq.Ayanamsa,
		Rashi:    filter,
	}
	switch kind {
	case rashifal.PeriodDay, rashifal.PeriodWeek:
		req.Date = lq.Date
		return req, nil
	case rashifal.PeriodMonth:
		year, month, err := parseGregorianYearMonth(r)
		if err != nil {
			return rashifal.Request{}, err
		}
		req.Year = year
		req.Month = month
		return req, nil
	case rashifal.PeriodYear:
		year, err := strconv.Atoi(r.URL.Query().Get("year"))
		if err != nil || year == 0 {
			return rashifal.Request{}, errString("year required")
		}
		req.Year = year
		return req, nil
	default:
		return rashifal.Request{}, errString("unknown period")
	}
}

func parseOptionalRashiFilter(r *http.Request) (int, error) {
	s := r.URL.Query().Get("rashi")
	if s == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 || n > 12 {
		return 0, errString("rashi must be 1-12")
	}
	return n, nil
}
