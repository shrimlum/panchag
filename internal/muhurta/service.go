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
	Location domain.Location
	Date     time.Time
	Ayanamsa ephemeris.Ayanamsa // reserved for future kaala refinements
}

// DailyResult bundles core muhurtas, choghadiya, and hora.
type DailyResult struct {
	Date       string           `json:"date"`
	Timezone   string           `json:"timezone"`
	Sunrise    time.Time        `json:"sunrise"`
	Sunset     time.Time        `json:"sunset"`
	Core       []Window         `json:"core"`
	Choghadiya []ChoghadiyaSlot `json:"choghadiya"`
	Hora       []HoraSlot       `json:"hora"`
}

// Daily returns muhurta tables for a civil date.
func (s *Service) Daily(ctx context.Context, req DailyRequest) (*DailyResult, error) {
	if s.Eph == nil {
		return nil, fmt.Errorf("muhurta: nil ephemeris")
	}
	_ = req.Ayanamsa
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
	sunrise := ephemeris.JulianDayToTime(sunriseJD)
	sunset := ephemeris.JulianDayToTime(sunsetJD)
	nextSunrise := ephemeris.JulianDayToTime(nextSunriseJD)
	wd := sunrise.In(locTZ).Weekday()
	return &DailyResult{
		Date:       fmt.Sprintf("%04d-%02d-%02d", y, m, d),
		Timezone:   tz,
		Sunrise:    sunrise,
		Sunset:     sunset,
		Core:       Core(sunrise, sunset, wd, nextSunrise),
		Choghadiya: Choghadiya(sunrise, sunset, nextSunrise, wd),
		Hora:       Hora(sunrise, sunset, nextSunrise, wd),
	}, nil
}
