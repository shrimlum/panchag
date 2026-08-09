package anga

import (
	"context"
	"fmt"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

// AttachEnds fills EndsAt on tithi/nakshatra/yoga by searching boundaries after sampleJD.
// Uses Sun/Moon positions under aya; max horizon is 2 days.
func AttachEnds(
	ctx context.Context,
	eph ephemeris.BodyLongitudes,
	sampleJD domain.JulianDay,
	aya ephemeris.Ayanamsa,
	t *Tithi,
	n *Nakshatra,
	y *Yoga,
) error {
	if eph == nil {
		return fmt.Errorf("anga: nil ephemeris")
	}
	lonAt := func(jd domain.JulianDay) (sun, moon float64, err error) {
		if err := ctx.Err(); err != nil {
			return 0, 0, err
		}
		pos, err := eph.Positions(ctx, jd, aya, []ephemeris.Body{ephemeris.Sun, ephemeris.Moon})
		if err != nil {
			return 0, 0, err
		}
		for _, p := range pos {
			switch p.Body {
			case ephemeris.Sun:
				sun = p.Longitude
			case ephemeris.Moon:
				moon = p.Longitude
			}
		}
		return sun, moon, nil
	}
	const maxDays = 2.0
	if t != nil && t.Number >= 1 {
		endJD, err := FindAngaEndJD(sampleJD, maxDays, t.Number-1, 30, func(jd domain.JulianDay) float64 {
			sun, moon, e := lonAt(jd)
			if e != nil {
				return 0
			}
			return ephemeris.Norm360(moon - sun)
		}, tithiWidth)
		if err == nil {
			tm := ephemeris.JulianDayToTime(endJD)
			t.EndsAt = &tm
		}
	}
	if n != nil && n.Number >= 1 {
		endJD, err := FindAngaEndJD(sampleJD, maxDays, n.Number-1, 27, func(jd domain.JulianDay) float64 {
			_, moon, e := lonAt(jd)
			if e != nil {
				return 0
			}
			return moon
		}, nakshatraWidth)
		if err == nil {
			tm := ephemeris.JulianDayToTime(endJD)
			n.EndsAt = &tm
		}
	}
	if y != nil && y.Number >= 1 {
		endJD, err := FindAngaEndJD(sampleJD, maxDays, y.Number-1, 27, func(jd domain.JulianDay) float64 {
			sun, moon, e := lonAt(jd)
			if e != nil {
				return 0
			}
			return ephemeris.Norm360(sun + moon)
		}, yogaWidth)
		if err == nil {
			tm := ephemeris.JulianDayToTime(endJD)
			y.EndsAt = &tm
		}
	}
	return nil
}
