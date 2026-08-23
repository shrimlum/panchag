package muhurta

import (
	"context"
	"fmt"
	"time"

	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

// Amrit Kalam start offset in ghatis (of 60) from nakshatra start; duration = nakshatra/15.
var amritKalamStartGhatis = [27]int{
	42, 48, 54, 52, 38, 35, 54, 44, 56, 54, 44, 42, 45, 44, 38, 38, 34, 38, 44, 48, 44, 34, 34, 42, 40, 48, 54,
}

// Weekday → auspicious nakshatra numbers (1–27) for Sarvartha Siddhi.
var sarvarthaSiddhi = map[time.Weekday][]int{
	time.Sunday:    {13, 19, 12, 21, 26, 8, 9},
	time.Monday:    {22, 4, 5, 8, 17},
	time.Tuesday:   {1, 26, 3, 9},
	time.Wednesday: {4, 17, 13, 3, 5},
	time.Thursday:  {27, 17, 1, 7, 8},
	time.Friday:    {27, 17, 1, 7, 22},
	time.Saturday:  {22, 4, 15},
}

// Moon nakshatra offset from Sun nakshatra (0-based, mod 27) that forms Ravi Yoga.
var raviYogaOffsets = []int{3, 5, 8, 9, 12, 19}

var gandaMoolNakshatras = map[int]bool{1: true, 9: true, 10: true, 18: true, 19: true, 27: true}
var panchakNakshatras = map[int]bool{22: true, 23: true, 24: true, 25: true, 26: true}

// DayYogas computes ephemeris-based day yogas and flags for one sunrise panchang day.
func DayYogas(
	ctx context.Context,
	eph ephemeris.Ephemeris,
	loc domain.Location,
	sunrise, nextSunrise time.Time,
	aya ephemeris.Ayanamsa,
) ([]YogaWindow, []DayFlag, error) {
	if eph == nil {
		return nil, nil, fmt.Errorf("muhurta: nil ephemeris")
	}
	sunriseJD := ephemeris.TimeToJulianDay(sunrise)
	pos, err := eph.Positions(ctx, sunriseJD, aya, []ephemeris.Body{ephemeris.Sun, ephemeris.Moon})
	if err != nil {
		return nil, nil, err
	}
	var sunLon, moonLon float64
	for _, p := range pos {
		switch p.Body {
		case ephemeris.Sun:
			sunLon = p.Longitude
		case ephemeris.Moon:
			moonLon = p.Longitude
		}
	}
	_, nak, _, _ := anga.FromLongitudes(sunLon, moonLon)
	if err := anga.AttachEnds(ctx, eph, sunriseJD, aya, nil, &nak, nil); err != nil {
		return nil, nil, err
	}

	wd := sunrise.Weekday()
	if loc.Timezone != "" {
		if locTZ, err := domain.LoadLocation(loc.Timezone); err == nil {
			wd = sunrise.In(locTZ).Weekday()
		}
	}

	var yogas []YogaWindow
	if sarvarthaActive(wd, nak.Number) {
		end := nextSunrise
		if nak.EndsAt != nil && nak.EndsAt.Before(end) {
			end = *nak.EndsAt
		}
		yogas = append(yogas, YogaWindow{
			Name: "Sarvartha Siddhi Yoga", Start: sunrise, End: end, Auspicious: true,
		})
	}

	_, sunNak, _, _ := anga.FromLongitudes(sunLon, sunLon)
	yogas = append(yogas, raviYogaWindows(sunrise, nextSunrise, sunNak.Number-1, ctx, eph, sunriseJD, aya)...)

	if ak, ok := amritKalamUdaya(ctx, eph, sunrise, nextSunrise, sunriseJD, aya); ok {
		yogas = append(yogas, ak)
	}

	yogas = append(yogas, gandaMoolWindows(ctx, eph, sunrise, nextSunrise, sunriseJD, aya)...)

	_, moonSign := anga.SignFromLongitude(moonLon)
	flags := []DayFlag{
		{Name: "Panchak", Active: panchakNakshatras[nak.Number]},
		{Name: "Ganda Mool", Active: gandaMoolNakshatras[nak.Number]},
		{Name: "Vinchudo", Active: moonSign == "Scorpio", Note: vinchudoNote(moonSign)},
	}
	return yogas, flags, nil
}

// gandaMoolWindows emits timed intervals while Moon occupies Ganda Mool nakshatras
// during the sunrise→nextSunrise day (keeps DayFlag for udaya-active convenience).
func gandaMoolWindows(
	ctx context.Context,
	eph ephemeris.Ephemeris,
	sunrise, nextSunrise time.Time,
	sampleJD domain.JulianDay,
	aya ephemeris.Ayanamsa,
) []YogaWindow {
	var out []YogaWindow
	for _, seg := range moonNakshatraSegments(ctx, eph, nextSunrise, sampleJD, aya) {
		nakNum := seg.nakIdx0 + 1
		if !gandaMoolNakshatras[nakNum] {
			continue
		}
		start, end := seg.start, seg.end
		if start.Before(sunrise) {
			start = sunrise
		}
		if end.After(nextSunrise) {
			end = nextSunrise
		}
		if end.After(start) {
			out = append(out, YogaWindow{
				Name: "Ganda Mool", Start: start, End: end, Auspicious: false,
			})
		}
	}
	return out
}

func sarvarthaActive(wd time.Weekday, nakNumber int) bool {
	for _, n := range sarvarthaSiddhi[wd] {
		if n == nakNumber {
			return true
		}
	}
	return false
}

func raviYogaWindows(
	sunrise, nextSunrise time.Time,
	sunNakIdx0 int,
	ctx context.Context,
	eph ephemeris.Ephemeris,
	startJD domain.JulianDay,
	aya ephemeris.Ayanamsa,
) []YogaWindow {
	var out []YogaWindow
	for _, seg := range moonNakshatraSegments(ctx, eph, nextSunrise, startJD, aya) {
		off := (seg.nakIdx0 - sunNakIdx0 + 27) % 27
		if !raviOffsetActive(off) {
			continue
		}
		start, end := seg.start, seg.end
		if start.Before(sunrise) {
			start = sunrise
		}
		if end.After(nextSunrise) {
			end = nextSunrise
		}
		if end.After(start) {
			out = append(out, YogaWindow{
				Name: "Ravi Yoga", Start: start, End: end, Auspicious: true,
			})
		}
	}
	return out
}

func raviOffsetActive(offset int) bool {
	for _, o := range raviYogaOffsets {
		if offset == o {
			return true
		}
	}
	return false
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

type nakSegment struct {
	nakIdx0 int
	start   time.Time
	end     time.Time
}

func moonNakshatraSegments(
	ctx context.Context,
	eph ephemeris.Ephemeris,
	nextSunrise time.Time,
	sampleJD domain.JulianDay,
	aya ephemeris.Ayanamsa,
) []nakSegment {
	pos, err := eph.Positions(ctx, sampleJD, aya, []ephemeris.Body{ephemeris.Moon})
	if err != nil || len(pos) == 0 {
		return nil
	}
	_, nak, _, _ := anga.FromLongitudes(0, pos[0].Longitude)
	if err := anga.AttachEnds(ctx, eph, sampleJD, aya, nil, &nak, nil); err != nil {
		return nil
	}
	startJD, err := findNakshatraStartJD(ctx, eph, sampleJD, nak.Number, aya)
	if err != nil {
		return nil
	}
	segEnd := nextSunrise
	if nak.EndsAt != nil {
		segEnd = *nak.EndsAt
	}
	out := []nakSegment{{
		nakIdx0: nak.Number - 1,
		start:   ephemeris.JulianDayToTime(startJD),
		end:     segEnd,
	}}
	if nak.EndsAt != nil && nak.EndsAt.Before(nextSunrise) {
		nextJD := ephemeris.TimeToJulianDay(*nak.EndsAt) + domain.JulianDay(1.0/86400.0)
		pos2, err := eph.Positions(ctx, nextJD, aya, []ephemeris.Body{ephemeris.Moon})
		if err == nil && len(pos2) > 0 {
			_, nak2, _, _ := anga.FromLongitudes(0, pos2[0].Longitude)
			_ = anga.AttachEnds(ctx, eph, nextJD, aya, nil, &nak2, nil)
			end2 := nextSunrise
			if nak2.EndsAt != nil && nak2.EndsAt.Before(end2) {
				end2 = *nak2.EndsAt
			}
			out = append(out, nakSegment{
				nakIdx0: nak2.Number - 1,
				start:   *nak.EndsAt,
				end:     end2,
			})
		}
	}
	return out
}

func findNakshatraStartJD(
	ctx context.Context,
	eph ephemeris.Ephemeris,
	atJD domain.JulianDay,
	nakNumber int,
	aya ephemeris.Ayanamsa,
) (domain.JulianDay, error) {
	if nakNumber < 1 || nakNumber > 27 {
		return 0, fmt.Errorf("bad nakshatra %d", nakNumber)
	}
	// Search backward: FindAngaEnd from sunrise would miss the start when already mid-nakshatra.
	prev := nakNumber - 2
	if prev < 0 {
		prev = 26
	}
	lonAt := func(jd domain.JulianDay) float64 {
		pos, err := eph.Positions(ctx, jd, aya, []ephemeris.Body{ephemeris.Moon})
		if err != nil || len(pos) == 0 {
			return 0
		}
		return pos[0].Longitude
	}
	return anga.FindAngaEndJD(atJD-domain.JulianDay(2), 2.5, prev, 27, lonAt, 360.0/27.0)
}

func vinchudoNote(moonSign string) string {
	if moonSign == "Scorpio" {
		return "Moon in Vrishchika (Scorpio)"
	}
	return ""
}
