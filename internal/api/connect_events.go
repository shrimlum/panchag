package api

import (
	"context"
	"time"

	"connectrpc.com/connect"

	panchangv1 "github.com/shrimlum/panchang/gen/panchang/v1"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/eclipse"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/planets"
	"github.com/shrimlum/panchang/internal/season"
)

type eventsService struct{ s *Server }

func (e *eventsService) ListEvents(ctx context.Context, req *connect.Request[panchangv1.ListEventsRequest]) (*connect.Response[panchangv1.ListEventsResponse], error) {
	if e.s.Deps.Planets == nil {
		return nil, connectUnavailable("events service not configured")
	}
	from, err := parseDateYYYYMMDD(req.Msg.GetFrom(), "from")
	if err != nil {
		return nil, e.s.connectRequestErr(err)
	}
	to, err := parseDateYYYYMMDD(req.Msg.GetTo(), "to")
	if err != nil {
		return nil, e.s.connectRequestErr(err)
	}
	aya, err := parseAyanamsaString(req.Msg.GetAyanamsa())
	if err != nil {
		return nil, e.s.connectRequestErr(err)
	}
	if err := validateDateRange(from, to, e.s.Opts.MaxRangeDays); err != nil {
		return nil, e.s.connectRequestErr(err)
	}
	evs, err := e.s.Deps.Planets.Events(ctx, planets.RangeRequest{
		From: from, To: to.Add(24*time.Hour - time.Second), Ayanamsa: aya,
	})
	if err != nil {
		return nil, e.s.connectErr("events", err)
	}
	out := &panchangv1.ListEventsResponse{}
	if err := encodeProto(map[string]any{
		"from": req.Msg.GetFrom(), "to": req.Msg.GetTo(), "events": evs,
	}, out); err != nil {
		return nil, e.s.connectErr("events encode", err)
	}
	return connect.NewResponse(out), nil
}

func (e *eventsService) NextSankranti(ctx context.Context, req *connect.Request[panchangv1.NextSankrantiRequest]) (*connect.Response[panchangv1.Ingress], error) {
	if e.s.Deps.Sankranti == nil {
		return nil, connectUnavailable("sankranti service not configured")
	}
	from := time.Now().UTC()
	if req.Msg.GetFrom() != "" {
		var err error
		from, err = parseDateYYYYMMDD(req.Msg.GetFrom(), "from")
		if err != nil {
			return nil, e.s.connectRequestErr(err)
		}
	}
	aya, err := parseAyanamsaString(req.Msg.GetAyanamsa())
	if err != nil {
		return nil, e.s.connectRequestErr(err)
	}
	ev, err := e.s.Deps.Sankranti.NextIngress(ctx, from, aya)
	if err != nil {
		return nil, e.s.connectErr("sankranti", err)
	}
	out := &panchangv1.Ingress{}
	if err := encodeProto(ev, out); err != nil {
		return nil, e.s.connectErr("sankranti encode", err)
	}
	return connect.NewResponse(out), nil
}

func (e *eventsService) ListEclipses(ctx context.Context, req *connect.Request[panchangv1.ListEclipsesRequest]) (*connect.Response[panchangv1.ListEclipsesResponse], error) {
	if e.s.Deps.Eclipse == nil {
		return nil, connectUnavailable("eclipse service not configured")
	}
	from, err := parseDateYYYYMMDD(req.Msg.GetFrom(), "from")
	if err != nil {
		return nil, e.s.connectRequestErr(err)
	}
	to, err := parseDateYYYYMMDD(req.Msg.GetTo(), "to")
	if err != nil {
		return nil, e.s.connectRequestErr(err)
	}
	aya, err := parseAyanamsaString(req.Msg.GetAyanamsa())
	if err != nil {
		return nil, e.s.connectRequestErr(err)
	}
	if err := validateDateRange(from, to, e.s.Opts.MaxRangeDays); err != nil {
		return nil, e.s.connectRequestErr(err)
	}
	var loc *domain.Location
	if req.Msg.Lat != nil || req.Msg.Lon != nil {
		if req.Msg.Lat == nil || req.Msg.Lon == nil {
			return nil, e.s.connectRequestErr(errString("lat and lon must be provided together"))
		}
		tz := req.Msg.GetTz()
		if tz == "" {
			tz = "UTC"
		}
		if err := validateTimezone(tz); err != nil {
			return nil, e.s.connectRequestErr(err)
		}
		l := domain.Location{
			Latitude: req.Msg.GetLat(), Longitude: req.Msg.GetLon(),
			Altitude: req.Msg.GetAlt(), Timezone: tz,
		}
		if err := ephemeris.ValidateLocation(l); err != nil {
			return nil, e.s.connectRequestErr(err)
		}
		loc = &l
	}
	list, err := e.s.Deps.Eclipse.Find(ctx, eclipse.FindRequest{
		From: from, To: to.Add(24*time.Hour - time.Second), Ayanamsa: aya,
		Location: loc, VisibleOnly: req.Msg.GetVisibleOnly(),
	})
	if err != nil {
		return nil, e.s.connectErr("eclipses", err)
	}
	payload := map[string]any{"from": req.Msg.GetFrom(), "to": req.Msg.GetTo(), "eclipses": list}
	if loc != nil {
		payload["location"] = map[string]any{
			"lat": loc.Latitude, "lon": loc.Longitude, "timezone": loc.Timezone,
		}
	}
	out := &panchangv1.ListEclipsesResponse{}
	if err := encodeProto(payload, out); err != nil {
		return nil, e.s.connectErr("eclipses encode", err)
	}
	return connect.NewResponse(out), nil
}

func (e *eventsService) ListSeasons(ctx context.Context, req *connect.Request[panchangv1.ListSeasonsRequest]) (*connect.Response[panchangv1.SeasonYear], error) {
	if e.s.Deps.Season == nil {
		return nil, connectUnavailable("seasons service not configured")
	}
	year := int(req.Msg.GetYear())
	if year < 1 || year > 9999 {
		return nil, e.s.connectRequestErr(errString("year required (1-9999)"))
	}
	if tz := req.Msg.GetTz(); tz != "" {
		if err := validateTimezone(tz); err != nil {
			return nil, e.s.connectRequestErr(err)
		}
	}
	res, err := e.s.Deps.Season.ForYear(ctx, season.YearRequest{Year: year, TZ: req.Msg.GetTz()})
	if err != nil {
		return nil, e.s.connectErr("seasons", err)
	}
	out := &panchangv1.SeasonYear{}
	if err := encodeProto(res, out); err != nil {
		return nil, e.s.connectErr("seasons encode", err)
	}
	return connect.NewResponse(out), nil
}
