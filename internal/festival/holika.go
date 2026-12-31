package festival

import (
	"context"
	"time"

	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/bhadra"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/holika"
	"github.com/shrimlum/panchang/internal/panchang"
)

func phalgunaPurnima(a DayAngas) bool {
	return a.TithiNumber == 15 && a.LunarMonth == 12
}

func (s *Service) evalHolika(
	ctx context.Context,
	aya ephemeris.Ayanamsa,
	daily *panchang.DailyResult,
	pradoshAngas DayAngas,
	pradoshT time.Time,
) (observes bool, reason string) {
	if daily == nil {
		return false, ""
	}
	eph := s.Panchang.Ephemeris()
	if eph == nil {
		return false, ""
	}
	scanStart := daily.Sunrise.Add(-6 * time.Hour)
	if daily.Sunset.After(daily.Sunrise) {
		scanStart = daily.Sunrise.Add(daily.Sunset.Sub(daily.Sunrise) / 2)
	}
	startJD := ephemeris.TimeToJulianDay(scanStart.UTC())
	endJD := ephemeris.TimeToJulianDay(daily.NextSunrise.UTC())
	karanas, err := anga.KaranasBetween(ctx, eph, startJD, endJD, aya, nil)
	if err != nil {
		return false, ""
	}
	midnight := holika.HinduMidnight(daily.Sunset, daily.NextSunrise)
	vishti, hasVishti := pickVishtiForHolika(karanas, pradoshT, daily.Sunset, daily.NextSunrise)

	active := phalgunaPurnima(pradoshAngas)
	effectivePradosh := pradoshT
	// Purnima may begin shortly after sunset+12m (Drik Holika often starts at Purnima onset).
	if !active && hasVishti && vishti.Start.After(pradoshT) && vishti.Start.Before(midnight) {
		if na, err := s.angasAt(ctx, aya, vishti.Start); err == nil {
			month := daily.LunarMonth.Number
			if month == 0 {
				month = pradoshAngas.LunarMonth
			}
			if na.TithiNumber == 15 && month == 12 {
				active = true
				effectivePradosh = vishti.Start
			}
		}
	}
	if !active {
		return false, ""
	}

	in := holika.Input{
		Sunset: daily.Sunset, NextSunrise: daily.NextSunrise, Pradosh: effectivePradosh,
		PurnimaActiveAtPradosh: true,
	}
	if hasVishti {
		parts, err := bhadra.Split(vishti.Start, vishti.End, bhadra.PairShuklaPurnimaKrishna3)
		if err != nil {
			return false, ""
		}
		in.BhadraStart, in.BhadraEnd = vishti.Start, vishti.End
		in.Punchha, in.Mukha = parts.Punchha, parts.Mukha
	}
	res, ok := holika.ChooseMuhurta(in)
	if !ok {
		return false, ""
	}
	if !holika.ObservesCivilDay(daily.Sunrise, daily.NextSunrise, res.Muhurta.Start) {
		return false, ""
	}
	return true, res.Reason
}

// resolveHolikaNeighbors enforces a single Holika civil day when two consecutive
// evenings qualify: prefer Bhadra-over / after-Bhadra; otherwise keep the later day.
func resolveHolikaNeighbors(days []DayContext) {
	better := func(r string) bool {
		return r == holika.ReasonBhadraOver || r == holika.ReasonAfterBhadra
	}
	for i := 0; i+1 < len(days); i++ {
		if !days[i].HolikaObserves || !days[i+1].HolikaObserves {
			continue
		}
		if better(days[i+1].HolikaReason) && !better(days[i].HolikaReason) {
			days[i].HolikaObserves = false
		} else if better(days[i].HolikaReason) && !better(days[i+1].HolikaReason) {
			days[i+1].HolikaObserves = false
		} else {
			days[i].HolikaObserves = false
		}
	}
}

func pickVishtiForHolika(karanas []anga.KaranaPeriod, pradosh, sunset, nextSunrise time.Time) (anga.KaranaPeriod, bool) {
	var best anga.KaranaPeriod
	found := false
	for _, k := range karanas {
		if k.Name != "Vishti" {
			continue
		}
		coversPradosh := (pradosh.Equal(k.Start) || pradosh.After(k.Start)) && pradosh.Before(k.End)
		overlapsNight := k.End.After(sunset) && k.Start.Before(nextSunrise)
		if !coversPradosh && !overlapsNight {
			continue
		}
		if coversPradosh {
			return k, true
		}
		if !found || k.End.After(best.End) {
			best = k
			found = true
		}
	}
	return best, found
}
