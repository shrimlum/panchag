package muhurta

import (
	"context"
	"time"

	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

// Amrit Kalam start offset in ghatis (of 60) from nakshatra start; duration = nakshatra/15.
var amritKalamStartGhatis = [27]int{
	42, 48, 54, 52, 38, 35, 54, 44, 56, 54, 44, 42, 45, 44, 38, 38, 34, 38, 44, 48, 44, 34, 34, 42, 40, 48, 54,
}

func amritKalamUdaya(
	ctx context.Context,
	eph ephemeris.Ephemeris,
	sunrise, nextSunrise time.Time,
	sampleJD domain.JulianDay,
	aya ephemeris.Ayanamsa,
) (YogaWindow, bool) {
	pos, err := eph.Positions(ctx, sampleJD, aya, []ephemeris.Body{ephemeris.Moon})
	if err != nil || len(pos) == 0 {
		return YogaWindow{}, false
	}
	_, nak, _, _ := anga.FromLongitudes(0, pos[0].Longitude)
	if err := anga.AttachEnds(ctx, eph, sampleJD, aya, nil, &nak, nil); err != nil {
		return YogaWindow{}, false
	}
	startJD, err := findNakshatraStartJD(ctx, eph, sampleJD, nak.Number, aya)
	if err != nil {
		return YogaWindow{}, false
	}
	segStart := ephemeris.JulianDayToTime(startJD)
	segEnd := nextSunrise
	if nak.EndsAt != nil {
		segEnd = *nak.EndsAt
	}
	ghati := amritKalamStartGhatis[nak.Number-1]
	dur := segEnd.Sub(segStart)
	if dur <= 0 {
		return YogaWindow{}, false
	}
	winStart := segStart.Add(time.Duration(float64(dur) * float64(ghati) / 60.0))
	winEnd := winStart.Add(dur / 15)
	if winEnd.Before(sunrise) || !winStart.Before(nextSunrise) {
		return YogaWindow{}, false
	}
	if winStart.Before(sunrise) {
		winStart = sunrise
	}
	if winEnd.After(nextSunrise) {
		winEnd = nextSunrise
	}
	if !winEnd.After(winStart) {
		return YogaWindow{}, false
	}
	return YogaWindow{Name: "Amrit Kalam", Start: winStart, End: winEnd, Auspicious: true}, true
}
