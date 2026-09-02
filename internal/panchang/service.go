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

// DailyRequest is the input for a daily panchang.
type DailyRequest struct {
	Location domain.Location
	Date     time.Time // civil date (year/month/day used); location timezone applies
	Ayanamsa ephemeris.Ayanamsa
}

// PlanetView is JSON-friendly planetary data.
type PlanetView struct {
	Name       string  `json:"name"`
	Sign       string  `json:"sign"`
	SignNumber int     `json:"sign_number"`
	Degrees    int     `json:"degrees"`
	Minutes    int     `json:"minutes"`
	Seconds    int     `json:"seconds"`
	Longitude  float64 `json:"longitude"`
	Speed      float64 `json:"speed_per_day"`
	Retrograde bool    `json:"retrograde"`
}

// DailyResult is the complete daily panchang payload.
type DailyResult struct {
	Date        string           `json:"date"`
	Timezone    string           `json:"timezone"`
	Latitude    float64          `json:"latitude"`
	Longitude   float64          `json:"longitude"`
	Ayanamsa    string           `json:"ayanamsa"`
	Sunrise     time.Time        `json:"sunrise"`
	Sunset      time.Time        `json:"sunset"`
	SunriseLocal  string           `json:"sunrise_local,omitempty"`
	SunsetLocal   string           `json:"sunset_local,omitempty"`
	NextSunrise   time.Time        `json:"next_sunrise"`
	Moonrise      *time.Time       `json:"moonrise,omitempty"`
	Moonset       *time.Time       `json:"moonset,omitempty"`
	MoonriseLocal string           `json:"moonrise_local,omitempty"`
	MoonsetLocal  string           `json:"moonset_local,omitempty"`
	Tithi       anga.Tithi       `json:"tithi"`
	Nakshatra   anga.Nakshatra   `json:"nakshatra"`
	Yoga        anga.Yoga        `json:"yoga"`
	Karana      anga.Karana        `json:"karana"`
	Karanas     []anga.KaranaPeriod `json:"karanas,omitempty"`
	Vara          anga.Vara            `json:"vara"`
	LunarMonth    anga.LunarMonth      `json:"lunar_month"`
	SolarMonth    sankranti.SauraMonth `json:"solar_month"`
	NextSankranti *sankranti.Ingress   `json:"next_sankranti,omitempty"`
	Planets       []PlanetView         `json:"planets"`
	Muhurtas      []muhurta.Window     `json:"muhurtas"`
	Yogas         []muhurta.YogaWindow `json:"yogas"`
	DayFlags      []muhurta.DayFlag    `json:"day_flags"`
}

var allBodies = []ephemeris.Body{
	ephemeris.Sun, ephemeris.Moon, ephemeris.Mars, ephemeris.Mercury,
	ephemeris.Jupiter, ephemeris.Venus, ephemeris.Saturn, ephemeris.Rahu, ephemeris.Ketu,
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

	// Civil Y-M-D from the request date (caller supplies calendar day, not an instant).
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

	// Udaya panchang: angas evaluated at sunrise.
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

	allPos, err := s.Eph.Positions(ctx, sunriseJD, req.Ayanamsa, allBodies)
	if err != nil {
		return nil, fmt.Errorf("all positions: %w", err)
	}
	planets := make([]PlanetView, 0, len(allPos))
	for _, p := range allPos {
		sn, sign := anga.SignFromLongitude(p.Longitude)
		deg, min, sec := anga.DMS(p.Longitude)
		planets = append(planets, PlanetView{
			Name:       anga.BodyName(p.Body),
			Sign:       sign,
			SignNumber: sn,
			Degrees:    deg,
			Minutes:    min,
			Seconds:    sec,
			Longitude:  p.Longitude,
			Speed:      p.Speed,
			Retrograde: p.Retrograde,
		})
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
