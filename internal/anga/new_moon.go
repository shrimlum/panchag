package anga

import (
	"context"
	"fmt"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

const (
	newMoonCoarseStep  = 0.25 // days
	newMoonHorizon     = 40.0 // days
	newMoonRefineIters = 48
)

// FindNewMoonAfter returns the next Sun–Moon conjunction at or after afterJD.
func FindNewMoonAfter(ctx context.Context, eph ephemeris.BodyLongitudes, afterJD domain.JulianDay, aya ephemeris.Ayanamsa) (domain.JulianDay, error) {
	return findNewMoon(ctx, eph, afterJD, aya, +1)
}

// FindNewMoonBefore returns the previous Sun–Moon conjunction strictly before beforeJD.
func FindNewMoonBefore(ctx context.Context, eph ephemeris.BodyLongitudes, beforeJD domain.JulianDay, aya ephemeris.Ayanamsa) (domain.JulianDay, error) {
	return findNewMoon(ctx, eph, beforeJD, aya, -1)
}

func findNewMoon(ctx context.Context, eph ephemeris.BodyLongitudes, near domain.JulianDay, aya ephemeris.Ayanamsa, dir int) (domain.JulianDay, error) {
	step := domain.JulianDay(newMoonCoarseStep)
	if dir < 0 {
		step = -step
	}
	prev := near
	ePrev, err := lunarElongation(ctx, eph, prev, aya)
	if err != nil {
		return 0, err
	}
	limit := near + domain.JulianDay(float64(dir)*newMoonHorizon)
	for jd := near + step; (dir > 0 && jd <= limit) || (dir < 0 && jd >= limit); jd += step {
		e, err := lunarElongation(ctx, eph, jd, aya)
		if err != nil {
			return 0, err
		}
		if crossedConjunction(ePrev, e, dir) {
			lo, hi := prev, jd
			if dir < 0 {
				lo, hi = jd, prev
			}
			nm := refineConjunction(ctx, eph, lo, hi, aya)
			if dir < 0 && !(nm < near) {
				prev, ePrev = jd, e
				continue
			}
			if dir > 0 && nm < near {
				prev, ePrev = jd, e
				continue
			}
			return nm, nil
		}
		prev, ePrev = jd, e
	}
	return 0, fmt.Errorf("anga: no new moon within %.0f days (dir=%d)", newMoonHorizon, dir)
}

func crossedConjunction(e0, e1 float64, dir int) bool {
	if dir > 0 {
		return e1 < e0 && (e0-e1) > 180
	}
	return e0 < e1 && (e1-e0) > 180
}

func refineConjunction(ctx context.Context, eph ephemeris.BodyLongitudes, lo, hi domain.JulianDay, aya ephemeris.Ayanamsa) domain.JulianDay {
	for i := 0; i < newMoonRefineIters; i++ {
		mid := (lo + hi) / 2
		e, err := lunarElongation(ctx, eph, mid, aya)
		if err != nil {
			return hi
		}
		// Prefer side still before conjunction (elong > 180).
		if e > 180 {
			lo = mid
		} else {
			hi = mid
		}
	}
	return hi
}

func lunarElongation(ctx context.Context, eph ephemeris.BodyLongitudes, jd domain.JulianDay, aya ephemeris.Ayanamsa) (float64, error) {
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

func sunLonAt(ctx context.Context, eph ephemeris.BodyLongitudes, jd domain.JulianDay, aya ephemeris.Ayanamsa) (float64, error) {
	pos, err := eph.Positions(ctx, jd, aya, []ephemeris.Body{ephemeris.Sun})
	if err != nil {
		return 0, err
	}
	if len(pos) == 0 {
		return 0, fmt.Errorf("anga: no sun position")
	}
	return pos[0].Longitude, nil
}
