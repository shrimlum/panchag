package fake

import (
	"context"
	"math"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

func (e *Ephemeris) Sunrise(_ context.Context, loc domain.Location, after domain.JulianDay) (domain.JulianDay, error) {
	if err := ephemeris.ValidateLocation(loc); err != nil {
		return 0, err
	}
	if math.Abs(loc.Latitude) > 66 {
		return 0, domain.ErrNoSunrise
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	// Sunrise of the civil day containing `after`, using fixed offset from BaseJD day number.
	day := math.Floor(float64(after))
	baseDay := math.Floor(float64(e.BaseJD))
	sr := domain.JulianDay(day + (float64(e.BaseJD) - baseDay) + e.SunriseOffsetDays)
	if sr < after {
		sr += 1
	}
	return sr, nil
}

func (e *Ephemeris) Sunset(ctx context.Context, loc domain.Location, after domain.JulianDay) (domain.JulianDay, error) {
	sr, err := e.Sunrise(ctx, loc, after)
	if err != nil {
		return 0, err
	}
	ss := sr + domain.JulianDay(e.DayLengthDays)
	if ss < after {
		sr2, err := e.Sunrise(ctx, loc, after+0.0001)
		if err != nil {
			return 0, err
		}
		return sr2 + domain.JulianDay(e.DayLengthDays), nil
	}
	return ss, nil
}

// moonOffset returns the day-fraction offset for fake moonrise.
func (e *Ephemeris) moonOffset() float64 {
	if e.MoonriseOffsetDays != 0 {
		return e.MoonriseOffsetDays
	}
	return 0.4
}

func (e *Ephemeris) Moonrise(_ context.Context, loc domain.Location, after domain.JulianDay) (domain.JulianDay, error) {
	if err := ephemeris.ValidateLocation(loc); err != nil {
		return 0, err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	day := math.Floor(float64(after))
	baseDay := math.Floor(float64(e.BaseJD))
	mr := domain.JulianDay(day + (float64(e.BaseJD) - baseDay) + e.moonOffset())
	if mr < after {
		mr += 1
	}
	return mr, nil
}

func (e *Ephemeris) Moonset(ctx context.Context, loc domain.Location, after domain.JulianDay) (domain.JulianDay, error) {
	mr, err := e.Moonrise(ctx, loc, after)
	if err != nil {
		return 0, err
	}
	// ~12.5 hours after moonrise for a simple fake.
	ms := mr + 0.52
	if ms < after {
		mr2, err := e.Moonrise(ctx, loc, after+0.0001)
		if err != nil {
			return 0, err
		}
		return mr2 + 0.52, nil
	}
	return ms, nil
}
