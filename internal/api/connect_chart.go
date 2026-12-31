package api

import (
	"context"
	"errors"
	"time"

	"connectrpc.com/connect"

	panchangv1 "github.com/shrimlum/panchang/gen/panchang/v1"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/kundali"
	"github.com/shrimlum/panchang/internal/shadbala"
)

type chartService struct{ s *Server }

func (c *chartService) CastKundali(ctx context.Context, req *connect.Request[panchangv1.BirthChartRequest]) (*connect.Response[panchangv1.KundaliChart], error) {
	if c.s.Deps.Kundali == nil {
		return nil, connectUnavailable("kundali service not configured")
	}
	kr, err := kundaliRequestFromProto(req.Msg)
	if err != nil {
		return nil, c.s.connectRequestErr(err)
	}
	res, err := c.s.Deps.Kundali.Cast(ctx, kr)
	if err != nil {
		return nil, c.s.connectErr("kundali", err)
	}
	out, err := encodeKundaliChart(res)
	if err != nil {
		return nil, c.s.connectErr("kundali encode", err)
	}
	return connect.NewResponse(out), nil
}

func (c *chartService) Vimshottari(ctx context.Context, req *connect.Request[panchangv1.BirthChartRequest]) (*connect.Response[panchangv1.DashaResult], error) {
	if c.s.Deps.Kundali == nil {
		return nil, connectUnavailable("kundali service not configured")
	}
	kr, err := kundaliRequestFromProto(req.Msg)
	if err != nil {
		return nil, c.s.connectRequestErr(err)
	}
	if kr.At.IsZero() {
		kr.At = time.Now().UTC()
	}
	kr.IncludeDasha = true
	res, err := c.s.Deps.Kundali.Cast(ctx, kr)
	if err != nil {
		return nil, c.s.connectErr("vimshottari", err)
	}
	out := &panchangv1.DashaResult{}
	if err := encodeProto(res.Dasha, out); err != nil {
		return nil, c.s.connectErr("vimshottari encode", err)
	}
	return connect.NewResponse(out), nil
}

func (c *chartService) Shadbala(ctx context.Context, req *connect.Request[panchangv1.BirthChartRequest]) (*connect.Response[panchangv1.ShadbalaResult], error) {
	if c.s.Deps.Shadbala == nil {
		return nil, connectUnavailable("shadbala service not configured")
	}
	body, bt, aya, err := birthFromProto(req.Msg)
	if err != nil {
		return nil, c.s.connectRequestErr(err)
	}
	res, err := c.s.Deps.Shadbala.Compute(ctx, shadbala.Request{
		Location: domain.Location{
			Latitude: body.Lat, Longitude: body.Lon, Altitude: body.Alt, Timezone: body.Tz,
		},
		BirthTime: bt, Ayanamsa: aya,
	})
	if err != nil {
		return nil, c.s.connectErr("shadbala", err)
	}
	out := &panchangv1.ShadbalaResult{}
	if err := encodeProto(res, out); err != nil {
		return nil, c.s.connectErr("shadbala encode", err)
	}
	return connect.NewResponse(out), nil
}

func (c *chartService) Ashtakavarga(ctx context.Context, req *connect.Request[panchangv1.BirthChartRequest]) (*connect.Response[panchangv1.AshtakavargaResult], error) {
	if c.s.Deps.Ashtakavarga == nil {
		return nil, connectUnavailable("ashtakavarga service not configured")
	}
	body, bt, aya, err := birthFromProto(req.Msg)
	if err != nil {
		return nil, c.s.connectRequestErr(err)
	}
	res, err := c.s.Deps.Ashtakavarga.Compute(ctx, kundali.Request{
		Location: domain.Location{
			Latitude: body.Lat, Longitude: body.Lon, Altitude: body.Alt, Timezone: body.Tz,
		},
		BirthTime: bt, Ayanamsa: aya,
	})
	if err != nil {
		return nil, c.s.connectErr("ashtakavarga", err)
	}
	out := &panchangv1.AshtakavargaResult{}
	if err := encodeProto(res, out); err != nil {
		return nil, c.s.connectErr("ashtakavarga encode", err)
	}
	return connect.NewResponse(out), nil
}

func (c *chartService) Match(ctx context.Context, req *connect.Request[panchangv1.MatchRequest]) (*connect.Response[panchangv1.MatchResult], error) {
	if c.s.Deps.Match == nil {
		return nil, connectUnavailable("match service not configured")
	}
	boyReq, err := matchPartyFromProto(req.Msg.GetBoy())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("boy: "+errMsg(err)))
	}
	girlReq, err := matchPartyFromProto(req.Msg.GetGirl())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("girl: "+errMsg(err)))
	}
	res, err := c.s.Deps.Match.Compute(ctx, boyReq, girlReq)
	if err != nil {
		return nil, c.s.connectErr("match", err)
	}
	out := &panchangv1.MatchResult{}
	if err := encodeProto(res, out); err != nil {
		return nil, c.s.connectErr("match encode", err)
	}
	return connect.NewResponse(out), nil
}

func matchPartyFromProto(b *panchangv1.BirthChartRequest) (kundali.Request, error) {
	body, bt, aya, err := birthFromProto(b)
	if err != nil {
		return kundali.Request{}, err
	}
	return kundali.Request{
		Location: domain.Location{
			Latitude: body.Lat, Longitude: body.Lon, Altitude: body.Alt, Timezone: body.Tz,
		},
		BirthTime: bt, Ayanamsa: aya,
	}, nil
}

func errMsg(err error) string {
	if msg, ok := clientMessage(err); ok {
		return msg
	}
	return "invalid request"
}