package api

import (
	"context"
	"errors"
	"time"

	"connectrpc.com/connect"

	panchangv1 "github.com/shrimlum/panchang/gen/panchang/v1"
	"github.com/shrimlum/panchang/internal/bs"
)

type calendarService struct{ s *Server }

func (c *calendarService) AdToBs(_ context.Context, req *connect.Request[panchangv1.AdToBsRequest]) (*connect.Response[panchangv1.AdToBsResponse], error) {
	if c.s.Deps.BS == nil {
		return nil, connectUnavailable("bs calendar not configured")
	}
	dateStr := req.Msg.GetDate()
	ad, err := parseDateYYYYMMDD(dateStr, "date")
	if err != nil {
		return nil, c.s.connectRequestErr(err)
	}
	bsDate, err := c.s.Deps.BS.FromAD(ad)
	if err != nil {
		return nil, c.s.connectRequestErr(err)
	}
	out := &panchangv1.AdToBsResponse{}
	if err := encodeProto(map[string]any{"ad": dateStr, "bs": bsDate}, out); err != nil {
		return nil, c.s.connectErr("ad-to-bs encode", err)
	}
	return connect.NewResponse(out), nil
}

func (c *calendarService) BsToAd(_ context.Context, req *connect.Request[panchangv1.BsToAdRequest]) (*connect.Response[panchangv1.BsToAdResponse], error) {
	if c.s.Deps.BS == nil {
		return nil, connectUnavailable("bs calendar not configured")
	}
	bsStr := req.Msg.GetBs()
	if bsStr == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("bs=YYYY-MM-DD required (Bikram Sambat)"))
	}
	t, err := time.Parse("2006-01-02", bsStr)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("bs must be YYYY-MM-DD"))
	}
	ad, err := c.s.Deps.BS.ToAD(bs.Date{Year: t.Year(), Month: int(t.Month()), Day: t.Day()})
	if err != nil {
		return nil, c.s.connectRequestErr(err)
	}
	return connect.NewResponse(&panchangv1.BsToAdResponse{
		Bs: bsStr, Ad: ad.Format("2006-01-02"),
	}), nil
}

func (c *calendarService) BsYear(_ context.Context, req *connect.Request[panchangv1.BsYearRequest]) (*connect.Response[panchangv1.BsYearView], error) {
	if c.s.Deps.BS == nil {
		return nil, connectUnavailable("bs calendar not configured")
	}
	year := int(req.Msg.GetYear())
	if year < 1 || year > 9999 {
		return nil, c.s.connectRequestErr(errString("year=BS_YEAR required (1-9999)"))
	}
	view, err := c.s.Deps.BS.YearOverview(year)
	if err != nil {
		return nil, c.s.connectRequestErr(err)
	}
	out := &panchangv1.BsYearView{}
	if err := encodeProto(view, out); err != nil {
		return nil, c.s.connectErr("bs year encode", err)
	}
	return connect.NewResponse(out), nil
}

func (c *calendarService) BsMonth(_ context.Context, req *connect.Request[panchangv1.BsMonthRequest]) (*connect.Response[panchangv1.BsMonthView], error) {
	if c.s.Deps.BS == nil {
		return nil, connectUnavailable("bs calendar not configured")
	}
	year, month := int(req.Msg.GetYear()), int(req.Msg.GetMonth())
	if year < 1 || year > 9999 {
		return nil, c.s.connectRequestErr(errString("year=BS_YEAR required (1-9999)"))
	}
	if month < 1 || month > 12 {
		return nil, c.s.connectRequestErr(errString("month=1..12 required (Baisakh=1 … Chaitra=12)"))
	}
	view, err := c.s.Deps.BS.MonthGrid(year, month)
	if err != nil {
		return nil, c.s.connectRequestErr(err)
	}
	out := &panchangv1.BsMonthView{}
	if err := encodeProto(view, out); err != nil {
		return nil, c.s.connectErr("bs month encode", err)
	}
	return connect.NewResponse(out), nil
}

func (c *calendarService) BsAdjustments(_ context.Context, req *connect.Request[panchangv1.BsAdjustmentsRequest]) (*connect.Response[panchangv1.BsAdjustmentsResponse], error) {
	if c.s.Deps.BS == nil {
		return nil, connectUnavailable("bs calendar not configured")
	}
	book := c.s.Deps.BS.Adjustments()
	if book == nil {
		return nil, connectUnavailable("bs adjustments not available (need generated + civil tables)")
	}
	y, nz, p, m, o := book.SummaryStats()
	payload := map[string]any{
		"scheme": book.Scheme, "description": book.Description,
		"years": y, "nonzero_months": nz, "delta_plus_1": p, "delta_minus_1": m, "delta_other": o,
		"conversion_note": "AD↔BS conversion uses civil tables; adjustments are for pattern study",
	}
	if req.Msg.GetDetail() {
		payload["years_detail"] = book.Years
		payload["months_nonzero"] = book.Months
	}
	out := &panchangv1.BsAdjustmentsResponse{}
	if err := encodeProto(payload, out); err != nil {
		return nil, c.s.connectErr("bs adjustments encode", err)
	}
	return connect.NewResponse(out), nil
}
