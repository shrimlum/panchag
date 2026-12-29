package api

import (
	"encoding/json"
	"fmt"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	panchangv1 "github.com/shrimlum/panchang/gen/panchang/v1"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/kundali"
	"github.com/shrimlum/panchang/internal/varga"
)

var protoJSON = protojson.UnmarshalOptions{DiscardUnknown: true}

// encodeProto maps a domain value into a proto message via matching json tags.
func encodeProto[T proto.Message](v any, out T) error {
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("marshal domain: %w", err)
	}
	if err := protoJSON.Unmarshal(b, out); err != nil {
		return fmt.Errorf("unmarshal proto: %w", err)
	}
	return nil
}

func locFromProto(lq *panchangv1.LocationQuery) (locQuery, error) {
	if lq == nil {
		return locQuery{}, errString("location required")
	}
	tz := lq.GetTz()
	if tz == "" {
		tz = "UTC"
	}
	if err := validateTimezone(tz); err != nil {
		return locQuery{}, err
	}
	var date time.Time
	var err error
	if lq.GetDate() == "" {
		date, err = defaultCivilDate(tz)
		if err != nil {
			return locQuery{}, err
		}
	} else {
		date, err = time.Parse("2006-01-02", lq.GetDate())
		if err != nil {
			return locQuery{}, errString("date must be YYYY-MM-DD")
		}
	}
	aya, err := ephemeris.ParseAyanamsa(lq.GetAyanamsa())
	if err != nil {
		return locQuery{}, errString("unsupported ayanamsa")
	}
	loc := domain.Location{
		Latitude: lq.GetLat(), Longitude: lq.GetLon(), Altitude: lq.GetAlt(), Timezone: tz,
	}
	if err := ephemeris.ValidateLocation(loc); err != nil {
		return locQuery{}, err
	}
	return locQuery{Location: loc, Date: date, Ayanamsa: aya}, nil
}

func birthFromProto(b *panchangv1.BirthChartRequest) (kundaliBody, time.Time, ephemeris.Ayanamsa, error) {
	if b == nil {
		return kundaliBody{}, time.Time{}, 0, errString("birth chart required")
	}
	body := kundaliBody{
		Lat: b.GetLat(), Lon: b.GetLon(), Alt: b.GetAlt(), Tz: b.GetTz(),
		BirthTime: b.GetBirthTime(), Ayanamsa: b.GetAyanamsa(), At: b.GetAt(),
		IncludeVargas: b.GetIncludeVargas(), IncludeDasha: b.GetIncludeDasha(),
	}
	if body.Tz == "" {
		body.Tz = "UTC"
	}
	if err := validateTimezone(body.Tz); err != nil {
		return body, time.Time{}, 0, err
	}
	if err := ephemeris.ValidateLocation(domain.Location{
		Latitude: body.Lat, Longitude: body.Lon, Altitude: body.Alt, Timezone: body.Tz,
	}); err != nil {
		return body, time.Time{}, 0, err
	}
	bt, err := time.Parse(time.RFC3339, body.BirthTime)
	if err != nil {
		return body, time.Time{}, 0, errString("birth_time must be RFC3339")
	}
	aya, err := ephemeris.ParseAyanamsa(body.Ayanamsa)
	if err != nil {
		return body, time.Time{}, 0, errString("unsupported ayanamsa")
	}
	return body, bt, aya, nil
}

func kundaliRequestFromProto(b *panchangv1.BirthChartRequest) (kundali.Request, error) {
	body, bt, aya, err := birthFromProto(b)
	if err != nil {
		return kundali.Request{}, err
	}
	at, err := parseOptionalAt(body.At)
	if err != nil {
		return kundali.Request{}, err
	}
	return kundali.Request{
		Location: domain.Location{
			Latitude: body.Lat, Longitude: body.Lon, Altitude: body.Alt, Timezone: body.Tz,
		},
		BirthTime: bt, Ayanamsa: aya, At: at,
		IncludeVargas: body.IncludeVargas, IncludeDasha: body.IncludeDasha,
	}, nil
}

func encodeKundaliChart(chart *kundali.Chart) (*panchangv1.KundaliChart, error) {
	if chart == nil {
		return nil, nil
	}
	// Proto vargas: map[string][]T → map[string]{placements}.
	type chartDTO struct {
		BirthTime      time.Time                               `json:"birth_time"`
		Timezone       string                                  `json:"timezone"`
		Latitude       float64                                 `json:"latitude"`
		Longitude      float64                                 `json:"longitude"`
		Ayanamsa       string                                  `json:"ayanamsa"`
		HouseSystem    string                                  `json:"house_system"`
		LagnaLongitude float64                                 `json:"lagna_longitude"`
		LagnaSign      string                                  `json:"lagna_sign"`
		LagnaSource    string                                  `json:"lagna_source,omitempty"`
		Planets        any                                     `json:"planets"`
		GrahaYuddha    any                                     `json:"graha_yuddha,omitempty"`
		Vargas         map[string]map[string][]varga.Placement `json:"vargas,omitempty"`
		Vimshottari    any                                     `json:"vimshottari,omitempty"`
	}
	dto := chartDTO{
		BirthTime: chart.BirthTime, Timezone: chart.Timezone,
		Latitude: chart.Latitude, Longitude: chart.Longitude,
		Ayanamsa: chart.Ayanamsa, HouseSystem: chart.HouseSystem,
		LagnaLongitude: chart.Lagna, LagnaSign: chart.LagnaSign,
		LagnaSource: chart.LagnaSource, Planets: chart.Planets, GrahaYuddha: chart.Wars,
		Vimshottari: chart.Dasha,
	}
	if len(chart.Vargas) > 0 {
		dto.Vargas = make(map[string]map[string][]varga.Placement, len(chart.Vargas))
		for id, pl := range chart.Vargas {
			dto.Vargas[id] = map[string][]varga.Placement{"placements": pl}
		}
	}
	out := &panchangv1.KundaliChart{}
	if err := encodeProto(dto, out); err != nil {
		return nil, err
	}
	return out, nil
}

func parseDateYYYYMMDD(s, field string) (time.Time, error) {
	if s == "" {
		return time.Time{}, errString(field + " required (YYYY-MM-DD)")
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, errString(field + " must be YYYY-MM-DD")
	}
	return t, nil
}

func parseOptionalDateYYYYMMDD(s, field string) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, errString(field + " must be YYYY-MM-DD")
	}
	return t, nil
}

func parseAyanamsaString(s string) (ephemeris.Ayanamsa, error) {
	aya, err := ephemeris.ParseAyanamsa(s)
	if err != nil {
		return 0, errString("unsupported ayanamsa")
	}
	return aya, nil
}

func clampLimit(n int32, min, max, defaultVal int) (int, error) {
	if n == 0 {
		return defaultVal, nil
	}
	if int(n) < min || int(n) > max {
		return 0, errString("limit out of range")
	}
	return int(n), nil
}
