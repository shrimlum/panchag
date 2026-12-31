package api

import (
	"context"
	"os"
	"strings"

	"connectrpc.com/connect"

	panchangv1 "github.com/shrimlum/panchang/gen/panchang/v1"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/places"
)

type metaService struct{ s *Server }

func licenseSourceURL() string {
	base := "https://github.com/shrimlum/panchag"
	if sha := strings.TrimSpace(os.Getenv("SOURCE_COMMIT")); sha != "" {
		return base + "/tree/" + sha
	}
	return base
}

func (m *metaService) GetLicense(_ context.Context, _ *connect.Request[panchangv1.GetLicenseRequest]) (*connect.Response[panchangv1.GetLicenseResponse], error) {
	return connect.NewResponse(&panchangv1.GetLicenseResponse{
		License: "AGPL-3.0",
		Notice:  "This network service uses Swiss Ephemeris under AGPL-3.0. Corresponding source is available from the public repository listed in source.",
		Source:  licenseSourceURL(),
	}), nil
}

type placesService struct{ s *Server }

func (p *placesService) Search(ctx context.Context, req *connect.Request[panchangv1.SearchPlacesRequest]) (*connect.Response[panchangv1.SearchPlacesResponse], error) {
	if p.s.Deps.Places == nil {
		return nil, connectUnavailable("places service not configured")
	}
	out, err := p.s.Deps.Places.Search(ctx, places.SearchRequest{
		Query: req.Msg.GetQ(), Limit: int(req.Msg.GetLimit()),
	})
	if err != nil {
		if _, ok := clientMessage(err); ok {
			return nil, p.s.connectRequestErr(err)
		}
		p.s.logInternal("places search", err)
		return nil, connectUnavailable("places upstream error")
	}
	resp := &panchangv1.SearchPlacesResponse{}
	if err := encodeProto(map[string]any{"results": out}, resp); err != nil {
		return nil, p.s.connectErr("places encode", err)
	}
	return connect.NewResponse(resp), nil
}

func (p *placesService) LookupTimezone(_ context.Context, req *connect.Request[panchangv1.LookupTimezoneRequest]) (*connect.Response[panchangv1.LookupTimezoneResponse], error) {
	if p.s.Deps.Timezone == nil {
		return nil, connectUnavailable("timezone lookup not configured")
	}
	lat, lon := req.Msg.GetLat(), req.Msg.GetLon()
	if err := ephemeris.ValidateLocation(domain.Location{Latitude: lat, Longitude: lon}); err != nil {
		return nil, p.s.connectRequestErr(err)
	}
	tz, err := p.s.Deps.Timezone.Lookup(lat, lon)
	if err != nil {
		return nil, connectNotFound("timezone not found")
	}
	return connect.NewResponse(&panchangv1.LookupTimezoneResponse{
		Lat: lat, Lon: lon, Timezone: tz,
	}), nil
}
