package muhurta

import (
	"context"
	"fmt"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

// Service computes extended daily muhurtas from sunrise/sunset.
type Service struct {
	Eph ephemeris.Ephemeris
}

// DailyRequest is input for muhurta calculation.
type DailyRequest struct {
	Location       domain.Location
	Date           time.Time
	Ayanamsa       ephemeris.Ayanamsa
	BirthNakshatra int // optional 1–27 for tarabalam
	BirthRashi     int // optional 1–12 for chandrabalam
}

// DailyResult bundles core muhurtas, choghadiya, hora, yogas, and extended tables.
type DailyResult struct {
	Date           string                 `json:"date"`
	Timezone       string                 `json:"timezone"`
	Sunrise        time.Time              `json:"sunrise"`
	Sunset         time.Time              `json:"sunset"`
	NextSunrise    time.Time              `json:"next_sunrise"`
	SunriseLocal   string                 `json:"sunrise_local,omitempty"`
	SunsetLocal    string                 `json:"sunset_local,omitempty"`
	Core           []Window               `json:"core"`
	Choghadiya     []ChoghadiyaSlot       `json:"choghadiya"`
	Hora           []HoraSlot             `json:"hora"`
	Yogas          []YogaWindow           `json:"yogas"`
	DayFlags       []DayFlag              `json:"day_flags"`
	UdayaLagna     []LagnaWindow          `json:"udaya_lagna,omitempty"`
	PanchakaRahita []PanchakaRahitaWindow `json:"panchaka_rahita,omitempty"`
	Tarabalam      *TaraResult            `json:"tarabalam,omitempty"`
	Chandrabalam   *ChandraBalamResult    `json:"chandrabalam,omitempty"`
	Highlights     Highlights             `json:"highlights,omitempty"`
}

// Daily returns muhurta tables for a civil date.
func (s *Service) Daily(ctx context.Context, req DailyRequest) (*DailyResult, error) {
	if s.Eph == nil {
		return nil, fmt.Errorf("muhurta: nil ephemeris")
	}
	if err := ephemeris.ValidateLocation(req.Location); err != nil {
		return nil, err
	}
	tz := req.Location.Timezone
	if tz == "" {
		tz = "UTC"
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

	sunrise := ephemeris.JulianDayToTime(sunriseJD)
	sunset := ephemeris.JulianDayToTime(sunsetJD)
	nextSunrise := ephemeris.JulianDayToTime(nextSunriseJD)
	prevSunset := ephemeris.JulianDayToTime(prevSunsetJD)
	wd := sunrise.In(locTZ).Weekday()

	aya := req.Ayanamsa
	if aya == 0 {
		aya = ephemeris.AyanamsaLahiri
	}
	bundle, err := ComputeDailyBundle(ctx, s.Eph, req.Location, sunrise, sunset, prevSunset, nextSunrise, wd, aya)
	if err != nil {
		return nil, err
	}

	res := &DailyResult{
		Date:           fmt.Sprintf("%04d-%02d-%02d", y, m, d),
		Timezone:       tz,
		Sunrise:        sunrise,
		Sunset:         sunset,
		NextSunrise:    nextSunrise,
		Core:           bundle.Core,
		Choghadiya:     Choghadiya(sunrise, sunset, nextSunrise, wd),
		Hora:           Hora(sunrise, sunset, nextSunrise, wd),
		Yogas:          bundle.Yogas,
		DayFlags:       bundle.DayFlags,
		UdayaLagna:     bundle.UdayaLagna,
		PanchakaRahita: bundle.PanchakaRahita,
	}

	if req.BirthNakshatra > 0 || req.BirthRashi > 0 {
		pos, err := s.Eph.Positions(ctx, sunriseJD, aya, []ephemeris.Body{ephemeris.Moon})
		if err == nil && len(pos) > 0 {
			if req.BirthNakshatra > 0 {
				tr := NakshatraNumberFromLon(pos[0].Longitude)
				if tara, err := Tarabalam(req.BirthNakshatra, tr); err == nil {
					res.Tarabalam = &tara
				}
			}
			if req.BirthRashi > 0 {
				tr := RashiNumberFromLon(pos[0].Longitude)
				if cb, err := Chandrabalam(req.BirthRashi, tr); err == nil {
					res.Chandrabalam = &cb
				}
			}
		}
	}

	AnnotateLocalClocks(res, locTZ)
	res.Highlights = BuildHighlights(res)
	return res, nil
}
