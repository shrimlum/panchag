package anga

import (
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

// FindAngaEndJD binary-searches when an anga function crosses the next boundary.
// angaValue returns current anga index 0-based; widthDeg is degrees per anga.
// lonAt returns the relevant longitude (or sum/elong) at jd.
func FindAngaEndJD(
	start domain.JulianDay,
	maxDays float64,
	currentIdx int,
	count int,
	lonAt func(jd domain.JulianDay) float64,
	widthDeg float64,
) (domain.JulianDay, error) {
	target := float64(currentIdx+1) * widthDeg
	if currentIdx+1 >= count {
		target = 360
	}
	lo := start
	hi := start + domain.JulianDay(maxDays)
	startLon := ephemeris.Norm360(lonAt(start))
	dist0 := forwardTo(startLon, target)
	if dist0 < 1e-9 {
		target = ephemeris.Norm360(target + widthDeg)
		if target == 0 {
			target = 360
		}
	}
	const iters = 50
	for i := 0; i < iters; i++ {
		mid := (lo + hi) / 2
		lon := ephemeris.Norm360(lonAt(mid))
		traveled := forwardDist(startLon, lon)
		need := forwardTo(startLon, target)
		if traveled >= need {
			hi = mid
		} else {
			lo = mid
		}
	}
	return hi, nil
}

func forwardTo(from, to float64) float64 {
	return ephemeris.Norm360(to - from)
}

func forwardDist(from, to float64) float64 {
	return ephemeris.Norm360(to - from)
}
