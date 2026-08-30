package electional

import (
	"context"
	"fmt"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/panchang"
)

const (
	ashadhaLunarMonth = 4
	kartikLunarMonth  = 8
	shuklaEkadashi    = 11
)

// ChaturmasBounds is the inclusive Devshayani through exclusive Devutthani civil range.
type ChaturmasBounds struct {
	Start time.Time // sunrise on Devshayani Ekadashi
	End   time.Time // sunrise on Devutthani Ekadashi (first day after Chaturmas)
}

// FindChaturmasBounds locates Devshayani and Devutthani Ekadashi observance days for a Gregorian year.
// Boundaries use sunrise on the civil observance day (Udaya / puurvaviddha), including kshaya
// Ekadashi when tithi 11 falls entirely between consecutive sunrises (e.g. Delhi 2026).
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
	start := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(year, 12, 31, 0, 0, 0, 0, time.UTC)
	var devshayani, devutthani time.Time
	var prev *panchang.DailyResult
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		if err := ctx.Err(); err != nil {
			return ChaturmasBounds{}, err
		}
		pd, err := panch.Daily(ctx, panchang.DailyRequest{Location: loc, Date: d, Ayanamsa: aya})
		if err != nil {
			return ChaturmasBounds{}, err
		}
		var next *panchang.DailyResult
		if mayNeedNextDay(pd) {
			next, err = panch.Daily(ctx, panchang.DailyRequest{Location: loc, Date: d.AddDate(0, 0, 1), Ayanamsa: aya})
			if err != nil {
				return ChaturmasBounds{}, err
			}
		}
		switch {
		case shuklaEkadashiObservance(pd, prev, next, ashadhaLunarMonth):
			if devshayani.IsZero() {
				devshayani = pd.Sunrise
			}
		case shuklaEkadashiObservance(pd, prev, next, kartikLunarMonth):
			devutthani = pd.Sunrise
		}
		prev = pd
	}
	if devshayani.IsZero() || devutthani.IsZero() {
		return ChaturmasBounds{}, fmt.Errorf("electional: chaturmas ekadashi not found for %d", year)
	}
	if !devutthani.After(devshayani) {
		return ChaturmasBounds{}, fmt.Errorf("electional: invalid chaturmas order for %d", year)
	}
	return ChaturmasBounds{Start: devshayani, End: devutthani}, nil
}

// shuklaEkadashiObservance reports whether pd is the Udaya observance day for Shukla Ekadashi
// in the given amanta lunar month (Drik puurvaviddha at sunrise).
func shuklaEkadashiObservance(pd, prev, next *panchang.DailyResult, lunarMonth int) bool {
	if pd == nil || pd.LunarMonth.Number != lunarMonth || pd.Tithi.Paksha != "Shukla" {
		return false
	}
	switch pd.Tithi.Number {
	case 10:
		// Kshaya Ekadashi: tithi 11 between this sunrise and the next.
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

func mayNeedNextDay(pd *panchang.DailyResult) bool {
	if pd == nil || pd.Tithi.Paksha != "Shukla" || pd.Tithi.Number != 10 {
		return false
	}
	m := pd.LunarMonth.Number
	return m == ashadhaLunarMonth || m == kartikLunarMonth
}

// InChaturmas reports whether query sunrise falls in the Chaturmas period.
func InChaturmas(querySunrise time.Time, bounds ChaturmasBounds) bool {
	if bounds.Start.IsZero() || bounds.End.IsZero() {
		return false
	}
	return !querySunrise.Before(bounds.Start) && querySunrise.Before(bounds.End)
}
