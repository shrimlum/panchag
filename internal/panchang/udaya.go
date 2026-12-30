package panchang

import (
	"context"
	"fmt"
	"time"

	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

// UdayaResult is the sunrise snapshot needed for Ekadashi / Chaturmas gates.
type UdayaResult struct {
	Sunrise    time.Time
	Tithi      anga.Tithi
	LunarMonth anga.LunarMonth
}

// Udaya computes sunrise tithi and amanta lunar month without the full daily payload.
func (s *Service) Udaya(ctx context.Context, req DailyRequest) (*UdayaResult, error) {
	if s.Eph == nil {
		return nil, fmt.Errorf("panchang: nil ephemeris")
	}
	if err := ephemeris.ValidateLocation(req.Location); err != nil {
		return nil, err
	}
	tz := req.Location.Timezone
	if tz == "" {
		tz = "UTC"
		req.Location.Timezone = tz
	}
	if _, err := domain.LoadLocation(tz); err != nil {
		return nil, err
	}

	y, m, d := req.Date.Date()
	dayStart, err := ephemeris.CivilDateStartJD(y, int(m), d, tz)
	if err != nil {
		return nil, err
	}
	sunriseJD, err := s.Eph.Sunrise(ctx, req.Location, dayStart)
	if err != nil {
		return nil, fmt.Errorf("sunrise: %w", err)
	}
	pos, err := s.Eph.Positions(ctx, sunriseJD, req.Ayanamsa, []ephemeris.Body{ephemeris.Sun, ephemeris.Moon})
	if err != nil {
		return nil, fmt.Errorf("positions: %w", err)
	}
	var sunLon, moonLon float64
	for _, p := range pos {
		switch p.Body {
		case ephemeris.Sun:
			sunLon = p.Longitude
		case ephemeris.Moon:
			moonLon = p.Longitude
		}
	}
	tithi, _, _, _ := anga.FromLongitudes(sunLon, moonLon)
	lunarMonth, err := anga.LunarMonthAmanta(ctx, s.Eph, sunriseJD, req.Ayanamsa)
	if err != nil {
		return nil, fmt.Errorf("lunar month: %w", err)
	}
	lunarMonth = lunarMonth.WithPurnimanta(tithi.Number)
	return &UdayaResult{
		Sunrise:    ephemeris.JulianDayToTime(sunriseJD),
		Tithi:      tithi,
		LunarMonth: lunarMonth,
	}, nil
}
