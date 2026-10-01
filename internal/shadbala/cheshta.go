package shadbala

import (
	"math"

	"github.com/shrimlum/panchang/internal/ephemeris"
)

var avgDailyMotion = map[ephemeris.Body]float64{
	ephemeris.Sun: 0.9856, ephemeris.Moon: 13.176, ephemeris.Mars: 0.524,
	ephemeris.Mercury: 1.383, ephemeris.Jupiter: 0.0831, ephemeris.Venus: 1.2,
	ephemeris.Saturn: 0.0335,
}

// CheshtaVirupa: Sun←Ayana, Moon←Paksha; others from Sun elongation (Sheeghra) + retro bonus.
func CheshtaVirupa(b ephemeris.Body, planetLon, sunLon float64, speed float64, retro bool, ayana, paksha float64) float64 {
	if b == ephemeris.Sun {
		return ClampVirupa(ayana)
	}
	if b == ephemeris.Moon {
		return ClampVirupa(paksha)
	}
	if retro {
		return 60
	}
	// Sheeghra: elongation from Sun / 3 (max at 180°).
	el := shortestArc(planetLon, sunLon)
	sheeghra := el / 3
	// Stationary / slow boost
	avg := avgDailyMotion[b]
	if avg > 0 && math.Abs(speed) < avg*0.1 {
		sheeghra = math.Max(sheeghra, 45)
	}
	return ClampVirupa(sheeghra)
}
