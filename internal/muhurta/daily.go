package muhurta

import (
	"context"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

// DailyBundle is core muhurtas plus day yogas and extended tables for one sunrise day.
type DailyBundle struct {
	Core           []Window
	Yogas          []YogaWindow
	DayFlags       []DayFlag
	UdayaLagna     []LagnaWindow
	PanchakaRahita []PanchakaRahitaWindow
}

// ComputeDailyBundle runs Core + DayYogas + Udaya Lagna + Panchaka Rahita.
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
	lagna, err := UdayaLagna(ctx, eph, loc, sunrise, nextSunrise, aya, 2*time.Minute)
	if err != nil {
		return DailyBundle{}, err
	}
	return DailyBundle{
		Core:           core,
		Yogas:          yogas,
		DayFlags:       flags,
		UdayaLagna:     lagna,
		PanchakaRahita: PanchakaRahita(sunrise, sunset, weekday),
	}, nil
}
