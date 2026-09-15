package api

import (
	"context"
	"time"

	"connectrpc.com/connect"

	panchangv1 "github.com/shrimlum/panchang/gen/panchang/v1"
	"github.com/shrimlum/panchang/internal/rashifal"
)

type rashifalService struct{ s *Server }

func (r *rashifalService) Daily(ctx context.Context, req *connect.Request[panchangv1.RashifalDailyRequest]) (*connect.Response[panchangv1.RashifalResult], error) {
	return r.run(ctx, rashifal.PeriodDay, req.Msg.GetLocation(), int(req.Msg.GetRashi()), 0, 0)
}

func (r *rashifalService) Weekly(ctx context.Context, req *connect.Request[panchangv1.RashifalDailyRequest]) (*connect.Response[panchangv1.RashifalResult], error) {
	return r.run(ctx, rashifal.PeriodWeek, req.Msg.GetLocation(), int(req.Msg.GetRashi()), 0, 0)
}

func (r *rashifalService) Monthly(ctx context.Context, req *connect.Request[panchangv1.RashifalMonthlyRequest]) (*connect.Response[panchangv1.RashifalResult], error) {
	return r.run(ctx, rashifal.PeriodMonth, req.Msg.GetLocation(), int(req.Msg.GetRashi()), int(req.Msg.GetYear()), int(req.Msg.GetMonth()))
}

func (r *rashifalService) Yearly(ctx context.Context, req *connect.Request[panchangv1.RashifalYearlyRequest]) (*connect.Response[panchangv1.RashifalResult], error) {
	return r.run(ctx, rashifal.PeriodYear, req.Msg.GetLocation(), int(req.Msg.GetRashi()), int(req.Msg.GetYear()), 0)
}

func (r *rashifalService) run(ctx context.Context, kind rashifal.PeriodKind, loc *panchangv1.LocationQuery, filterRashi, year, month int) (*connect.Response[panchangv1.RashifalResult], error) {
	if r.s.Deps.Rashifal == nil {
		return nil, connectUnavailable("rashifal unavailable")
	}
	lq, err := locFromProto(loc)
	if err != nil {
		return nil, r.s.connectRequestErr(err)
	}
	if filterRashi != 0 && (filterRashi < 1 || filterRashi > 12) {
		return nil, r.s.connectRequestErr(errString("rashi must be 1-12"))
	}
	req := rashifal.Request{
		Location: lq.Location, Ayanamsa: lq.Ayanamsa, Rashi: filterRashi,
	}
	switch kind {
	case rashifal.PeriodDay, rashifal.PeriodWeek:
		req.Date = lq.Date
	case rashifal.PeriodMonth:
		if year < 1 || year > 9999 || month < 1 || month > 12 {
			return nil, r.s.connectRequestErr(errString("year and month required (month 1-12)"))
		}
		req.Year, req.Month = year, time.Month(month)
	case rashifal.PeriodYear:
		if year < 1 || year > 9999 {
			return nil, r.s.connectRequestErr(errString("year required (1-9999)"))
		}
		req.Year = year
	}
	var res *rashifal.Result
	switch kind {
	case rashifal.PeriodDay:
		res, err = r.s.Deps.Rashifal.Daily(ctx, req)
	case rashifal.PeriodWeek:
		res, err = r.s.Deps.Rashifal.Weekly(ctx, req)
	case rashifal.PeriodMonth:
		res, err = r.s.Deps.Rashifal.Monthly(ctx, req)
	case rashifal.PeriodYear:
		res, err = r.s.Deps.Rashifal.Yearly(ctx, req)
	}
	if err != nil {
		return nil, r.s.connectErr("rashifal", err)
	}
	out := &panchangv1.RashifalResult{}
	if err := encodeProto(res, out); err != nil {
		return nil, r.s.connectErr("rashifal encode", err)
	}
	return connect.NewResponse(out), nil
}
