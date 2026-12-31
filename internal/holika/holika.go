// Package holika chooses Holika Dahan muhurta using Drik Bhadra-over / Punchha rules.
package holika

import (
	"time"

	"github.com/shrimlum/panchang/internal/domain"
)

const (
	ReasonBhadraOver      = "bhadra_over"
	ReasonAfterBhadra     = "after_bhadra"
	ReasonPunchha         = "punchha"
	ReasonPradoshFallback = "pradosh_fallback"
	ReasonAfterPradosh    = "after_pradosh"
)

// Input is the evening window and Bhadra parts for one Holika candidate night.
type Input struct {
	Sunset, NextSunrise      time.Time
	Pradosh                  time.Time
	PurnimaActiveAtPradosh   bool
	BhadraStart, BhadraEnd   time.Time
	Punchha, Mukha           domain.Interval
}

// Result is the recommended Holika Dahan muhurta.
type Result struct {
	Muhurta domain.Interval
	Reason  string
}

// HinduMidnight is the night midpoint (same center as muhurta.Nishita).
func HinduMidnight(sunset, nextSunrise time.Time) time.Time {
	if !nextSunrise.After(sunset) {
		return sunset
	}
	return sunset.Add(nextSunrise.Sub(sunset) / 2)
}

// ChooseMuhurta picks Holika Dahan time within Pradosh→Hindu-midnight.
// Returns false when Purnima is not active at Pradosh.
func ChooseMuhurta(in Input) (Result, bool) {
	if !in.PurnimaActiveAtPradosh {
		return Result{}, false
	}
	if !in.NextSunrise.After(in.Sunset) {
		return Result{}, false
	}
	midnight := HinduMidnight(in.Sunset, in.NextSunrise)
	pradosh := in.Pradosh
	if pradosh.Before(in.Sunset) {
		pradosh = in.Sunset
	}
	windowEnd := midnight
	if !windowEnd.After(pradosh) {
		return Result{}, false
	}

	bhadraActiveAtPradosh := !pradosh.Before(in.BhadraStart) && pradosh.Before(in.BhadraEnd)
	bhadraOverAtPradosh := !pradosh.Before(in.BhadraEnd) || in.BhadraEnd.IsZero()

	// 1. Pradosh + Purnima + Bhadra already over.
	if bhadraOverAtPradosh || in.BhadraStart.IsZero() {
		return Result{
			Muhurta: domain.Interval{Start: pradosh, End: windowEnd},
			Reason:  ReasonBhadraOver,
		}, true
	}

	// 2. Bhadra covers Pradosh but ends before Hindu midnight → after Bhadra.
	if bhadraActiveAtPradosh && in.BhadraEnd.Before(midnight) && !in.BhadraEnd.Before(pradosh) {
		start := in.BhadraEnd
		if start.Before(pradosh) {
			start = pradosh
		}
		if start.Before(windowEnd) {
			return Result{
				Muhurta: domain.Interval{Start: start, End: windowEnd},
				Reason:  ReasonAfterBhadra,
			}, true
		}
	}

	// 3. Bhadra runs past midnight → Punchha ∩ [Pradosh, midnight] (never Mukha).
	if !in.BhadraEnd.Before(midnight) {
		if p, ok := intersect(in.Punchha, pradosh, windowEnd); ok {
			return Result{Muhurta: p, Reason: ReasonPunchha}, true
		}
		// 4. Punchha not in window → Pradosh fallback (still not Mukha).
		return Result{
			Muhurta: domain.Interval{Start: pradosh, End: windowEnd},
			Reason:  ReasonPradoshFallback,
		}, true
	}

	// 5. Rare: after Pradosh before midnight.
	if pradosh.Before(windowEnd) {
		return Result{
			Muhurta: domain.Interval{Start: pradosh, End: windowEnd},
			Reason:  ReasonAfterPradosh,
		}, true
	}
	return Result{}, false
}

// ObservesCivilDay reports whether muhurtaStart falls on the panchang day
// [civilSunrise, nextSunrise).
func ObservesCivilDay(civilSunrise, nextSunrise, muhurtaStart time.Time) bool {
	if muhurtaStart.IsZero() || !nextSunrise.After(civilSunrise) {
		return false
	}
	return (muhurtaStart.Equal(civilSunrise) || muhurtaStart.After(civilSunrise)) &&
		muhurtaStart.Before(nextSunrise)
}

func intersect(iv domain.Interval, winStart, winEnd time.Time) (domain.Interval, bool) {
	start := iv.Start
	end := iv.End
	if start.Before(winStart) {
		start = winStart
	}
	if end.After(winEnd) {
		end = winEnd
	}
	if !start.Before(end) {
		return domain.Interval{}, false
	}
	return domain.Interval{Start: start, End: end}, true
}
