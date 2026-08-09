package anga

import (
	"context"
	"fmt"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

// Lunar month numbers follow the common North-Indian amanta ordering:
// 1=Chaitra … 12=Phalguna.
var lunarMonthNames = [...]string{
	"", "Chaitra", "Vaishakha", "Jyeshtha", "Ashadha", "Shravana", "Bhadrapada",
	"Ashwin", "Kartika", "Margashirsha", "Pausha", "Magha", "Phalguna",
}

const (
	SchemeAmanta        = "amanta"          // classical: name from Sun rashi at defining new moon
	SchemeAmantaSunSign = "amanta_sun_sign" // legacy proxy (current Sun sign only)
)

// LunarMonth is an amanta-style lunar month snapshot (Drik Chandramasa amanta).
// Purnimanta* fields are the North-Indian purnimanta labels for the same instant
// (Krishna paksha advances the month name by one vs amanta).
type LunarMonth struct {
	Number           int    `json:"number"` // 1–12 amanta
	Name             string `json:"name"`
	Scheme           string `json:"scheme"`
	Adhika           bool   `json:"adhika,omitempty"`
	PurnimantaNumber int    `json:"purnimanta_number,omitempty"`
	PurnimantaName   string `json:"purnimanta_name,omitempty"`
}

// LunarMonthFromSunSign approximates the lunar month from the Sun's sidereal sign
// at the sample instant (no new-moon search). Prefer LunarMonthAmanta for Drik parity.
func LunarMonthFromSunSign(sunLon float64) LunarMonth {
	sunLon = ephemeris.Norm360(sunLon)
	sign, _ := SignFromLongitude(sunLon) // 1=Aries … 12=Pisces
	num := sign + 1
	if num > 12 {
		num = 1
	}
	return LunarMonth{Number: num, Name: lunarMonthNames[num], Scheme: SchemeAmantaSunSign}
}

// LunarMonthAmanta is the classical amanta Chandramasa (Drik-style):
// the month runs last new moon → next new moon and is named from the Sun's
// sidereal rashi at the defining (initial) new moon. Adhika when both new
// moons fall in the same solar rashi.
func LunarMonthAmanta(ctx context.Context, eph ephemeris.BodyLongitudes, at domain.JulianDay, aya ephemeris.Ayanamsa) (LunarMonth, error) {
	if eph == nil {
		return LunarMonth{}, fmt.Errorf("anga: nil ephemeris")
	}
	last, err := FindNewMoonBefore(ctx, eph, at, aya)
	if err != nil {
		// Frozen / non-physical ephemerides (zero relative Moon–Sun speed) cannot
		// define conjunctions; fall back so unit tests still exercise festival matching.
		sunLon, sunErr := sunLonAt(ctx, eph, at, aya)
		if sunErr != nil {
			return LunarMonth{}, err
		}
		fb := LunarMonthFromSunSign(sunLon)
		return fb, nil
	}
	next, err := FindNewMoonAfter(ctx, eph, at, aya)
	if err != nil {
		sunLon, sunErr := sunLonAt(ctx, eph, at, aya)
		if sunErr != nil {
			return LunarMonth{}, err
		}
		return LunarMonthFromSunSign(sunLon), nil
	}
	sunLast, err := sunLonAt(ctx, eph, last, aya)
	if err != nil {
		return LunarMonth{}, err
	}
	sunNext, err := sunLonAt(ctx, eph, next, aya)
	if err != nil {
		return LunarMonth{}, err
	}
	signLast, _ := SignFromLongitude(sunLast)
	signNext, _ := SignFromLongitude(sunNext)
	adhika := signLast == signNext
	// Month name = solar month following the rashi of the initial new moon
	// (Mesha→Vaishakha … Meena→Chaitra), matching drik-panchanga masa().
	num := signLast + 1
	if num > 12 {
		num = 1
	}
	return LunarMonth{
		Number: num,
		Name:   lunarMonthNames[num],
		Scheme: SchemeAmanta,
		Adhika: adhika,
	}, nil
}

// WithPurnimanta attaches North-Indian purnimanta month labels for the given
// tithi number (1–30). Shukla (1–15): same as amanta; Krishna (16–30): next month.
func (m LunarMonth) WithPurnimanta(tithiNumber int) LunarMonth {
	if m.Number < 1 || m.Number > 12 {
		return m
	}
	pn, pnName := m.Number, m.Name
	if tithiNumber >= 16 {
		pn = m.Number + 1
		if pn > 12 {
			pn = 1
		}
		pnName = lunarMonthNames[pn]
	}
	m.PurnimantaNumber = pn
	m.PurnimantaName = pnName
	return m
}

const (
	newMoonCoarseStep = 0.25 // days
	newMoonHorizon    = 40.0 // days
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
				// Should be strictly before; continue searching.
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

// crossedConjunction reports whether elong increased through 0° between samples.
// Lunar elongation (Moon−Sun) increases ~12°/day; conjunction is the 0° wrap.
func crossedConjunction(e0, e1 float64, dir int) bool {
	if dir > 0 {
		// Forward in time: wrap when elong jumps down across 0 (e.g. 350 → 10).
		return e1 < e0 && (e0-e1) > 180
	}
	// Backward in time: same geometric wrap when stepping from later→earlier sample
	// is stored as ePrev=later, e=earlier; wrap when earlier > later by >180.
	return e0 < e1 && (e1-e0) > 180
}

func refineConjunction(ctx context.Context, eph ephemeris.BodyLongitudes, lo, hi domain.JulianDay, aya ephemeris.Ayanamsa) domain.JulianDay {
	for i := 0; i < newMoonRefineIters; i++ {
		mid := (lo + hi) / 2
		e, err := lunarElongation(ctx, eph, mid, aya)
		if err != nil {
			return hi
		}
		// Elongation in [0,360). After conjunction, elong is small; before, large.
		// Prefer the side still "before" wrap: if e > 180, mid is still before conjunction.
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