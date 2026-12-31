package shadbala

import (
	"math"

	"github.com/shrimlum/panchang/internal/ephemeris"
)

// dayStrong / nightStrong for Natonnata.
var dayStrong = map[ephemeris.Body]bool{
	ephemeris.Sun: true, ephemeris.Jupiter: true, ephemeris.Venus: true,
}
var nightStrong = map[ephemeris.Body]bool{
	ephemeris.Moon: true, ephemeris.Mars: true, ephemeris.Saturn: true,
}

// NatonnataVirupa: day birth → day grahas 60 / night 0; night birth inverse; Mercury 60 always.
// Plateau form kept for formula pins; ComputeKala uses NatonnataVirupaAt.
func NatonnataVirupa(b ephemeris.Body, isDay bool) float64 {
	if b == ephemeris.Mercury {
		return 60
	}
	if isDay {
		if dayStrong[b] {
			return 60
		}
		if nightStrong[b] {
			return 0
		}
	} else {
		if nightStrong[b] {
			return 60
		}
		if dayStrong[b] {
			return 0
		}
	}
	return 30
}

// NatonnataVirupaAt: continuous Natonnata from distance-to-noon day weight; Mercury always 60.
// Day planets get 60×w, night planets 60×(1−w), with w = (12 − |hours from local noon|) / 12.
func NatonnataVirupaAt(b ephemeris.Body, jd, sunrise, sunset, nextSunrise float64) float64 {
	if b == ephemeris.Mercury {
		return 60
	}
	_ = nextSunrise
	w := noonDayWeight(jd, sunrise, sunset)
	if dayStrong[b] {
		return 60 * w
	}
	if nightStrong[b] {
		return 60 * (1 - w)
	}
	return 30
}

// noonDayWeight peaks at 1 at local solar noon (midpoint of sunrise–sunset) and falls to 0 at ±12h.
func noonDayWeight(jd, sunrise, sunset float64) float64 {
	if sunset <= sunrise {
		sunset += 1
	}
	noon := (sunrise + sunset) / 2
	dh := math.Abs(jd-noon) * 24
	if dh > 12 {
		dh = 12
	}
	return (12 - dh) / 12
}
