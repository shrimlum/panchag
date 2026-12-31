package shadbala

import (
	"github.com/shrimlum/panchang/internal/ephemeris"
)

// ClampCheshta allows sheeghra kendra/3 up to 120 (full 360°/3), matching Drik when
// the unreduced Cheshta Kendra is used for outer grahas (classical fold caps at 60).
func ClampCheshta(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 120 {
		return 120
	}
	return v
}

func isOuterGraha(b ephemeris.Body) bool {
	return b == ephemeris.Mars || b == ephemeris.Jupiter || b == ephemeris.Saturn
}

// CheshtaVirupa: Sun←Ayana, Moon←Paksha; others from sheeghra vs seeghrocha.
// Outer (Mars/Jup/Sat): unreduced norm360(avg−sun)/3 (0–120; matches Drik >60).
// Mercury: BPHS ((mean+true)/2 − seeghrocha) folded /3; seeghrocha = aphelion.
// Venus: (180 − shortestArc(true, sun)) / 3.
func CheshtaVirupa(b ephemeris.Body, trueLon, meanLon, seeghrocha, ayanaOrPaksha float64) float64 {
	if b == ephemeris.Sun {
		return ClampVirupa(ayanaOrPaksha)
	}
	if b == ephemeris.Moon {
		return ClampVirupa(ayanaOrPaksha)
	}
	ref := norm360(seeghrocha)
	if isOuterGraha(b) {
		avg := norm360((norm360(trueLon) + norm360(meanLon)) / 2)
		kendra := norm360(avg - ref)
		return ClampCheshta(kendra / 3)
	}
	if b == ephemeris.Mercury {
		// Helio vs aphelion: when true==mean==helio, kendra from seeghrocha only.
		kendra := norm360(norm360(trueLon) - ref)
		if kendra > 180 {
			kendra = 360 - kendra
		}
		return ClampVirupa(kendra / 3)
	}
	// Venus: folded elongation from Sun.
	el := shortestArc(trueLon, ref)
	return ClampVirupa((180 - el) / 3)
}

// MeanLongitudeApprox returns a sidereal mean longitude from J2000 tropical mean elements.
func MeanLongitudeApprox(b ephemeris.Body, jd, ayanamsaDeg float64) float64 {
	type el struct{ l0, n float64 }
	tab := map[ephemeris.Body]el{
		ephemeris.Sun:     {280.46646, 0.98564736},
		ephemeris.Moon:    {218.3165, 13.176396},
		ephemeris.Mercury: {252.25084, 4.09233445},
		ephemeris.Venus:   {181.97973, 1.60213034},
		ephemeris.Mars:    {355.433, 0.524071},
		ephemeris.Jupiter: {34.351519, 0.0831294},
		ephemeris.Saturn:  {50.077444, 0.0334979},
	}
	e, ok := tab[b]
	if !ok {
		return 0
	}
	dt := jd - 2451545.0
	trop := norm360(e.l0 + e.n*dt)
	sid := norm360(trop - ayanamsaDeg)
	// Inferior grahas: geocentric mean ≈ Sun's mean (heliocentric mean is not usable for sheeghra).
	if b == ephemeris.Mercury || b == ephemeris.Venus {
		sun := tab[ephemeris.Sun]
		sunTrop := norm360(sun.l0 + sun.n*dt)
		return norm360(sunTrop - ayanamsaDeg)
	}
	return sid
}
