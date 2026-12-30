package sankranti

import (
	"context"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

// RiseSetWindows computes sunrise/sunset/next sunrise/prev sunset for a civil date.
func (s *Service) RiseSetWindows(ctx context.Context, loc domain.Location, date time.Time) (DayWindows, error) {
	tz := loc.Timezone
	if tz == "" {
		tz = "UTC"
		loc.Timezone = tz
	}
	y, m, d := date.Date()
	dayStart, err := ephemeris.CivilDateStartJD(y, int(m), d, tz)
	if err != nil {
		return DayWindows{}, err
	}
	sunriseJD, err := s.Eph.Sunrise(ctx, loc, dayStart)
	if err != nil {
		return DayWindows{}, err
	}
	sunsetJD, err := s.Eph.Sunset(ctx, loc, sunriseJD)
	if err != nil {
		return DayWindows{}, err
	}
	nextSunriseJD, err := s.Eph.Sunrise(ctx, loc, sunriseJD+domain.JulianDay(0.001))
	if err != nil {
		return DayWindows{}, err
	}
	prevY, prevM, prevD := date.AddDate(0, 0, -1).Date()
	prevStart, err := ephemeris.CivilDateStartJD(prevY, int(prevM), prevD, tz)
	if err != nil {
		return DayWindows{}, err
	}
	prevSunriseJD, err := s.Eph.Sunrise(ctx, loc, prevStart)
	if err != nil {
		return DayWindows{}, err
	}
	prevSunsetJD, err := s.Eph.Sunset(ctx, loc, prevSunriseJD)
	if err != nil {
		return DayWindows{}, err
	}
	return DayWindows{
		Sunrise:     ephemeris.JulianDayToTime(sunriseJD),
		Sunset:      ephemeris.JulianDayToTime(sunsetJD),
		NextSunrise: ephemeris.JulianDayToTime(nextSunriseJD),
		PrevSunset:  ephemeris.JulianDayToTime(prevSunsetJD),
	}, nil
}
