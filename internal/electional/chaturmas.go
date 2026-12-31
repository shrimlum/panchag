package electional

import (
	"context"
	"fmt"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

const (
	ashadhaLunarMonth = 4
	kartikLunarMonth  = 8
	shuklaEkadashi    = 11
)

// ChaturmasBounds is the inclusive Devshayani through exclusive Devutthani civil range.
// Dates are UTC midnight. They are shared by nearby locations whose sunrises differ slightly,
// so they must not be sunrise instants.
type ChaturmasBounds struct {
	Start time.Time // Devshayani Ekadashi
	End   time.Time // Devutthani Ekadashi (first day after Chaturmas)
}

// FindChaturmasBounds locates Devshayani and Devutthani Ekadashi observance days for a Gregorian year
// (Udaya / puurvaviddha, including kshaya between consecutive sunrises).
// It returns ErrHighLatitude where the sun does not rise every day of the search.
func FindChaturmasBounds(
	ctx context.Context,
	panch PanchangProvider,
	loc domain.Location,
	year int,
	aya ephemeris.Ayanamsa,
) (ChaturmasBounds, error) {
	if panch == nil {
		return ChaturmasBounds{}, fmt.Errorf("electional: nil panchang for chaturmas")
	}
	// Ashadha and Kartik Shukla Ekadashi, including adhika-month shifts.
	devshayani, err := findShuklaEkadashi(ctx, panch, loc, aya,
		time.Date(year, 5, 1, 0, 0, 0, 0, time.UTC),
		time.Date(year, 8, 31, 0, 0, 0, 0, time.UTC),
		ashadhaLunarMonth)
	if err != nil {
		return ChaturmasBounds{}, err
	}
	devutthani, err := findShuklaEkadashi(ctx, panch, loc, aya,
		time.Date(year, 9, 15, 0, 0, 0, 0, time.UTC),
		time.Date(year, 12, 15, 0, 0, 0, 0, time.UTC),
		kartikLunarMonth)
	if err != nil {
		return ChaturmasBounds{}, err
	}
	if devshayani.IsZero() || devutthani.IsZero() {
		return ChaturmasBounds{}, fmt.Errorf("electional: chaturmas ekadashi not found for %d", year)
	}
	if !devutthani.After(devshayani) {
		return ChaturmasBounds{}, fmt.Errorf("electional: invalid chaturmas order for %d", year)
	}
	return ChaturmasBounds{Start: devshayani, End: devutthani}, nil
}

func findShuklaEkadashi(
	ctx context.Context,
	panch PanchangProvider,
	loc domain.Location,
	aya ephemeris.Ayanamsa,
	start, end time.Time,
	lunarMonth int,
) (time.Time, error) {
	prev, err := loadUdayaDay(ctx, panch, loc, start.AddDate(0, 0, -1), aya)
	if err != nil {
		return time.Time{}, err
	}
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		if err := ctx.Err(); err != nil {
			return time.Time{}, err
		}
		pd, err := loadUdayaDay(ctx, panch, loc, d, aya)
		if err != nil {
			return time.Time{}, err
		}
		var next *udayaDay
		if mayNeedNextDay(pd) {
			next, err = loadUdayaDay(ctx, panch, loc, d.AddDate(0, 0, 1), aya)
			if err != nil {
				return time.Time{}, err
			}
		}
		if shuklaEkadashiObservance(pd, prev, next, lunarMonth) {
			return d, nil
		}
		prev = pd
	}
	return time.Time{}, nil
}

// shuklaEkadashiObservance reports whether pd is the Udaya observance day for Shukla Ekadashi
// in the given amanta lunar month (Drik puurvaviddha at sunrise).
func shuklaEkadashiObservance(pd, prev, next *udayaDay, lunarMonth int) bool {
	if pd == nil || pd.LunarMonth.Adhika || pd.LunarMonth.Number != lunarMonth || pd.Tithi.Paksha != "Shukla" {
		return false
	}
	switch pd.Tithi.Number {
	case 10:
		return next != nil && next.Tithi.Number >= 12
	case shuklaEkadashi:
		if prev != nil && prev.LunarMonth.Number == lunarMonth &&
			prev.Tithi.Paksha == "Shukla" && prev.Tithi.Number == shuklaEkadashi {
			return false // vriddhi: previous civil day observes
		}
		return true
	default:
		return false
	}
}

func mayNeedNextDay(pd *udayaDay) bool {
	if pd == nil || pd.Tithi.Paksha != "Shukla" || pd.Tithi.Number != 10 {
		return false
	}
	m := pd.LunarMonth.Number
	return m == ashadhaLunarMonth || m == kartikLunarMonth
}

// InChaturmas reports whether a civil date (UTC midnight) falls in the Chaturmas period.
func InChaturmas(date time.Time, bounds ChaturmasBounds) bool {
	if bounds.Start.IsZero() || bounds.End.IsZero() {
		return false
	}
	return !date.Before(bounds.Start) && date.Before(bounds.End)
}
