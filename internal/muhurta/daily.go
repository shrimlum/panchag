package muhurta

import (
	"context"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

// DailyBundle is core muhurtas plus day yogas for one sunrise panchang day.
type DailyBundle struct {
	Core     []Window
	Yogas    []YogaWindow
	DayFlags []DayFlag
}

// ComputeDailyBundle runs Core + DayYogas for a sunrise day.
func ComputeDailyBundle(
	ctx context.Context,
	eph ephemeris.Ephemeris,
	loc domain.Location,
	sunrise, sunset, prevSunset, nextSunrise time.Time,
	weekday time.Weekday,
	aya ephemeris.Ayanamsa,
) (DailyBundle, error) {
	core := Core(sunrise, sunset, weekday, prevSunset, nextSunrise)
	yogas, flags, err := DayYogas(ctx, eph, loc, sunrise, nextSunrise, aya)
	if err != nil {
		return DailyBundle{}, err
	}
	return DailyBundle{Core: core, Yogas: yogas, DayFlags: flags}, nil
}
