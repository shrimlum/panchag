package anga

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

// KaranaPeriod is one karana span within a panchang day (typically sunrise to next sunrise).
type KaranaPeriod struct {
	Karana
	Start      time.Time `json:"start_time"`
	End        time.Time `json:"end_time"`
	StartLocal string    `json:"start_local,omitempty"`
	EndLocal   string    `json:"end_local,omitempty"`
}

// KaranasBetween lists karana periods from startJD up to (but not including) endJD.
func KaranasBetween(
	ctx context.Context,
	eph ephemeris.BodyLongitudes,
	startJD, endJD domain.JulianDay,
	aya ephemeris.Ayanamsa,
	loc *time.Location,
) ([]KaranaPeriod, error) {
	if eph == nil {
		return nil, fmt.Errorf("anga: nil ephemeris")
	}
	if endJD <= startJD {
		return nil, nil
	}
	lonAt := func(jd domain.JulianDay) (float64, error) {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		pos, err := eph.Positions(ctx, jd, aya, []ephemeris.Body{ephemeris.Sun, ephemeris.Moon})
		if err != nil {
			return 0, err
		}
		var sun, moon float64
		for _, p := range pos {
			switch p.Body {
			case ephemeris.Sun:
				sun = p.Longitude
			case ephemeris.Moon:
				moon = p.Longitude
			}
		}
		return ephemeris.Norm360(moon - sun), nil
	}

	var out []KaranaPeriod
	cur := startJD
	const maxPeriods = 12
	for cur < endJD && len(out) < maxPeriods {
		elong, err := lonAt(cur)
		if err != nil {
			return out, err
		}
		k := karanaFromElongation(elong)
		kIdx := int(math.Floor(elong / karanaWidth))
		if kIdx >= 60 {
			kIdx = 59
		}
		endKJD, err := FindAngaEndJD(cur, 1.5, kIdx, 60, func(jd domain.JulianDay) float64 {
			e, eerr := lonAt(jd)
			if eerr != nil {
				return 0
			}
			return e
		}, karanaWidth)
		if err != nil {
			break
		}
		if endKJD <= cur {
			break
		}
		if endKJD > endJD {
			endKJD = endJD
		}
		startT := ephemeris.JulianDayToTime(cur)
		endT := ephemeris.JulianDayToTime(endKJD)
		p := KaranaPeriod{Karana: k, Start: startT, End: endT}
		if loc != nil {
			p.StartLocal = domain.FormatLocalClock12(startT, loc)
			p.EndLocal = domain.FormatLocalClock12(endT, loc)
		}
		out = append(out, p)
		cur = endKJD
	}
	return out, nil
}
