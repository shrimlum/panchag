package api

import (
	"context"
	"errors"
	"time"

	"connectrpc.com/connect"

	panchangv1 "github.com/shrimlum/panchang/gen/panchang/v1"
	"github.com/shrimlum/panchang/internal/electional"
	"github.com/shrimlum/panchang/internal/festival"
	"github.com/shrimlum/panchang/internal/muhurta"
	"github.com/shrimlum/panchang/internal/panchang"
)

type panchangService struct{ s *Server }

func (p *panchangService) GetDaily(ctx context.Context, req *connect.Request[panchangv1.GetDailyPanchangRequest]) (*connect.Response[panchangv1.DailyPanchang], error) {
	lq, err := locFromProto(req.Msg.GetLocation())
	if err != nil {
		return nil, p.s.connectRequestErr(err)
	}
	res, err := p.s.Deps.Panchang.Daily(ctx, panchang.DailyRequest{
		Location: lq.Location, Date: lq.Date, Ayanamsa: lq.Ayanamsa,
	})
	if err != nil {
		return nil, p.s.connectErr("daily panchang", err)
	}
	out := &panchangv1.DailyPanchang{}
	if err := encodeProto(res, out); err != nil {
		return nil, p.s.connectErr("daily panchang encode", err)
	}
	return connect.NewResponse(out), nil
}

func (p *panchangService) GetFestivalsDay(ctx context.Context, req *connect.Request[panchangv1.GetFestivalsDayRequest]) (*connect.Response[panchangv1.FestivalsDay], error) {
	if p.s.Deps.Festival == nil {
		return nil, connectUnavailable("festival service not configured")
	}
	lq, err := locFromProto(req.Msg.GetLocation())
	if err != nil {
		return nil, p.s.connectRequestErr(err)
	}
	res, err := p.s.Deps.Festival.Day(ctx, festival.DayRequest{
		Location: lq.Location, Date: lq.Date, Ayanamsa: lq.Ayanamsa,
	})
	if err != nil {
		return nil, p.s.connectErr("festivals day", err)
	}
	out := &panchangv1.FestivalsDay{}
	if err := encodeProto(res, out); err != nil {
		return nil, p.s.connectErr("festivals day encode", err)
	}
	return connect.NewResponse(out), nil
}

func (p *panchangService) GetFestivalsMonth(ctx context.Context, req *connect.Request[panchangv1.GetFestivalsMonthRequest]) (*connect.Response[panchangv1.FestivalsMonth], error) {
	if p.s.Deps.Festival == nil {
		return nil, connectUnavailable("festival service not configured")
	}
	lq, err := locFromProto(req.Msg.GetLocation())
	if err != nil {
		return nil, p.s.connectRequestErr(err)
	}
	year, month := int(req.Msg.GetYear()), int(req.Msg.GetMonth())
	if year < 1 || year > 9999 || month < 1 || month > 12 {
		return nil, p.s.connectRequestErr(errString("year and month required (month 1-12)"))
	}
	res, err := p.s.Deps.Festival.Month(ctx, festival.MonthRequest{
		Location: lq.Location, Year: year, Month: time.Month(month), Ayanamsa: lq.Ayanamsa,
	})
	if err != nil {
		return nil, p.s.connectErr("festivals month", err)
	}
	out := &panchangv1.FestivalsMonth{}
	if err := encodeProto(res, out); err != nil {
		return nil, p.s.connectErr("festivals month encode", err)
	}
	return connect.NewResponse(out), nil
}

type muhurtaService struct{ s *Server }

func (m *muhurtaService) GetDaily(ctx context.Context, req *connect.Request[panchangv1.GetMuhurtaDailyRequest]) (*connect.Response[panchangv1.MuhurtaDaily], error) {
	if m.s.Deps.Muhurta == nil {
		return nil, connectUnavailable("muhurta service not configured")
	}
	lq, err := locFromProto(req.Msg.GetLocation())
	if err != nil {
		return nil, m.s.connectRequestErr(err)
	}
	res, err := m.s.Deps.Muhurta.Daily(ctx, muhurta.DailyRequest{
		Location: lq.Location, Date: lq.Date, Ayanamsa: lq.Ayanamsa,
		BirthNakshatra: int(req.Msg.GetBirthNakshatra()), BirthRashi: int(req.Msg.GetBirthRashi()),
	})
	if err != nil {
		return nil, m.s.connectErr("muhurta daily", err)
	}
	out := &panchangv1.MuhurtaDaily{}
	if err := encodeProto(res, out); err != nil {
		return nil, m.s.connectErr("muhurta daily encode", err)
	}
	return connect.NewResponse(out), nil
}

func (m *muhurtaService) ForPurpose(ctx context.Context, req *connect.Request[panchangv1.MuhurtaForRequest]) (*connect.Response[panchangv1.MuhurtaFor], error) {
	if m.s.Deps.Electional == nil {
		return nil, connectUnavailable("electional service not configured")
	}
	lq, err := locFromProto(req.Msg.GetLocation())
	if err != nil {
		return nil, m.s.connectRequestErr(err)
	}
	if req.Msg.GetPurpose() == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("purpose required"))
	}
	birthDate, err := parseOptionalDateYYYYMMDD(req.Msg.GetBirthDate(), "birth_date")
	if err != nil {
		return nil, m.s.connectRequestErr(err)
	}
	limit, err := clampLimit(req.Msg.GetLimit(), 1, 20, 0)
	if err != nil {
		return nil, m.s.connectRequestErr(err)
	}
	res, err := m.s.Deps.Electional.For(ctx, electional.ForRequest{
		Location: lq.Location, Date: lq.Date, Ayanamsa: lq.Ayanamsa,
		Purpose: req.Msg.GetPurpose(),
		BirthNakshatra: int(req.Msg.GetBirthNakshatra()), BirthRashi: int(req.Msg.GetBirthRashi()),
		BirthDate: birthDate, Limit: limit,
	})
	if err != nil {
		return nil, m.s.connectErr("muhurta for", err)
	}
	out := &panchangv1.MuhurtaFor{}
	if err := encodeProto(res, out); err != nil {
		return nil, m.s.connectErr("muhurta for encode", err)
	}
	return connect.NewResponse(out), nil
}

func (m *muhurtaService) Month(ctx context.Context, req *connect.Request[panchangv1.MuhurtaMonthRequest]) (*connect.Response[panchangv1.MuhurtaMonth], error) {
	if m.s.Deps.Electional == nil {
		return nil, connectUnavailable("electional service not configured")
	}
	lq, err := locFromProto(req.Msg.GetLocation())
	if err != nil {
		return nil, m.s.connectRequestErr(err)
	}
	year, month := int(req.Msg.GetYear()), int(req.Msg.GetMonth())
	if year < 1 || year > 9999 || month < 1 || month > 12 {
		return nil, m.s.connectRequestErr(errString("year and month required (month 1-12)"))
	}
	if req.Msg.GetPurpose() == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("purpose required"))
	}
	birthDate, err := parseOptionalDateYYYYMMDD(req.Msg.GetBirthDate(), "birth_date")
	if err != nil {
		return nil, m.s.connectRequestErr(err)
	}
	limit, err := clampLimit(req.Msg.GetLimit(), 1, 31, 0)
	if err != nil {
		return nil, m.s.connectRequestErr(err)
	}
	res, err := m.s.Deps.Electional.Month(ctx, electional.MonthRequest{
		Location: lq.Location, Year: year, Month: month, Ayanamsa: lq.Ayanamsa,
		Purpose: req.Msg.GetPurpose(),
		BirthNakshatra: int(req.Msg.GetBirthNakshatra()), BirthRashi: int(req.Msg.GetBirthRashi()),
		BirthDate: birthDate, Limit: limit,
	})
	if err != nil {
		return nil, m.s.connectErr("muhurta month", err)
	}
	out := &panchangv1.MuhurtaMonth{}
	if err := encodeProto(res, out); err != nil {
		return nil, m.s.connectErr("muhurta month encode", err)
	}
	return connect.NewResponse(out), nil
}

func (m *muhurtaService) ListPurposes(_ context.Context, _ *connect.Request[panchangv1.ListPurposesRequest]) (*connect.Response[panchangv1.ListPurposesResponse], error) {
	if m.s.Deps.Electional == nil {
		return nil, connectUnavailable("electional service not configured")
	}
	out := &panchangv1.ListPurposesResponse{}
	if err := encodeProto(map[string]any{"purposes": m.s.Deps.Electional.Purposes()}, out); err != nil {
		return nil, m.s.connectErr("muhurta purposes encode", err)
	}
	return connect.NewResponse(out), nil
}
