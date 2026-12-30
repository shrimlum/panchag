// Package panchang orchestrates a complete daily panchang calculation.
package panchang

import (
	"context"
	"fmt"
	"time"

	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/muhurta"
	"github.com/shrimlum/panchang/internal/sankranti"
)

// Service computes daily panchang using an Ephemeris port.
type Service struct {
	Eph       ephemeris.Ephemeris
	Sankranti *sankranti.Service // optional; created from Eph when nil
}

// Daily computes panchang for the civil date at the given location.
func (s *Service) Daily(ctx context.Context, req DailyRequest) (*DailyResult, error) {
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
	locTZ, err := domain.LoadLocation(tz)
	if err != nil {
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
	sunsetJD, err := s.Eph.Sunset(ctx, req.Location, sunriseJD)
	if err != nil {
		return nil, fmt.Errorf("sunset: %w", err)
	}
	nextSunriseJD, err := s.Eph.Sunrise(ctx, req.Location, sunriseJD+domain.JulianDay(0.001))
	if err != nil {
		return nil, fmt.Errorf("next sunrise: %w", err)
	}

	sunrise := ephemeris.JulianDayToTime(sunriseJD)
	sunset := ephemeris.JulianDayToTime(sunsetJD)
	nextSunrise := ephemeris.JulianDayToTime(nextSunriseJD)

	prevY, prevM, prevD := time.Date(y, m, d, 0, 0, 0, 0, locTZ).AddDate(0, 0, -1).Date()
	prevStart, err := ephemeris.CivilDateStartJD(prevY, int(prevM), prevD, tz)
	if err != nil {
		return nil, err
	}
	prevSunriseJD, err := s.Eph.Sunrise(ctx, req.Location, prevStart)
	if err != nil {
		return nil, fmt.Errorf("prev sunrise: %w", err)
	}
	prevSunsetJD, err := s.Eph.Sunset(ctx, req.Location, prevSunriseJD)
	if err != nil {
		return nil, fmt.Errorf("prev sunset: %w", err)
	}
	prevSunset := ephemeris.JulianDayToTime(prevSunsetJD)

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
	tithi, nak, yoga, karana := anga.FromLongitudes(sunLon, moonLon)
	_ = anga.AttachEnds(ctx, s.Eph, sunriseJD, req.Ayanamsa, &tithi, &nak, &yoga)
	karanas, _ := anga.KaranasBetween(ctx, s.Eph, sunriseJD, nextSunriseJD, req.Ayanamsa, locTZ)
	vara, err := anga.VaraFromSunrise(sunrise, tz)
	if err != nil {
		return nil, err
	}
	lunarMonth, err := anga.LunarMonthAmanta(ctx, s.Eph, sunriseJD, req.Ayanamsa)
	if err != nil {
		return nil, fmt.Errorf("lunar month: %w", err)
	}
	lunarMonth = lunarMonth.WithPurnimanta(tithi.Number)

	planets, err := s.planetViews(ctx, sunriseJD, req.Ayanamsa)
	if err != nil {
		return nil, err
	}

	localWeekday := sunrise.In(locTZ).Weekday()
	bundle, err := muhurta.ComputeDailyBundle(ctx, s.Eph, req.Location, sunrise, sunset, prevSunset, nextSunrise, localWeekday, req.Ayanamsa)
	if err != nil {
		return nil, fmt.Errorf("muhurta: %w", err)
	}

	var moonrise, moonset *time.Time
	if mrJD, err := s.Eph.Moonrise(ctx, req.Location, sunriseJD); err == nil {
		t := ephemeris.JulianDayToTime(mrJD)
		moonrise = &t
	}
	if msJD, err := s.Eph.Moonset(ctx, req.Location, sunriseJD); err == nil {
		t := ephemeris.JulianDayToTime(msJD)
		moonset = &t
	}

	sk := s.Sankranti
	if sk == nil {
		sk = &sankranti.Service{Eph: s.Eph}
	}
	civilDate := time.Date(y, m, d, 0, 0, 0, 0, locTZ)
	dayInfo, err := sk.DayInfo(ctx, req.Location, req.Ayanamsa, civilDate, sankranti.DayWindows{
		Sunrise:     sunrise,
		Sunset:      sunset,
		NextSunrise: nextSunrise,
		PrevSunset:  prevSunset,
	})
	if err != nil {
		return nil, fmt.Errorf("sankranti: %w", err)
	}

	muhurtas := bundle.Core
	for i := range muhurtas {
		muhurtas[i].StartLocal = domain.FormatLocalClock12(muhurtas[i].Start, locTZ)
		muhurtas[i].EndLocal = domain.FormatLocalClock12(muhurtas[i].End, locTZ)
	}
	yogas := bundle.Yogas
	for i := range yogas {
		yogas[i].StartLocal = domain.FormatLocalClock12(yogas[i].Start, locTZ)
		yogas[i].EndLocal = domain.FormatLocalClock12(yogas[i].End, locTZ)
	}

	var moonriseLocal, moonsetLocal string
	if moonrise != nil {
		moonriseLocal = domain.FormatLocalClock12(*moonrise, locTZ)
	}
	if moonset != nil {
		moonsetLocal = domain.FormatLocalClock12(*moonset, locTZ)
	}

	return &DailyResult{
		Date:          fmt.Sprintf("%04d-%02d-%02d", y, m, d),
		Timezone:      tz,
		Latitude:      req.Location.Latitude,
		Longitude:     req.Location.Longitude,
		Ayanamsa:      req.Ayanamsa.String(),
		Sunrise:       sunrise,
		Sunset:        sunset,
		SunriseLocal:  domain.FormatLocalClock12(sunrise, locTZ),
		SunsetLocal:   domain.FormatLocalClock12(sunset, locTZ),
		NextSunrise:   nextSunrise,
		Moonrise:      moonrise,
		Moonset:       moonset,
		MoonriseLocal: moonriseLocal,
		MoonsetLocal:  moonsetLocal,
		Tithi:         tithi,
		Nakshatra:     nak,
		Yoga:          yoga,
		Karana:        karana,
		Karanas:       karanas,
		Vara:          vara,
		LunarMonth:    lunarMonth,
		SolarMonth:    dayInfo.SolarMonth,
		NextSankranti: dayInfo.NextSankranti,
		Planets:       planets,
		Muhurtas:      muhurtas,
		Yogas:         yogas,
		DayFlags:      bundle.DayFlags,
	}, nil
}
