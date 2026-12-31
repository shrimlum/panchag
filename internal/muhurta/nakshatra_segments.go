package muhurta

import (
	"context"
	"fmt"
	"time"

	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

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
