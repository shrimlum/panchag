package shadbala

import "github.com/shrimlum/panchang/internal/ephemeris"

// Classical Naisargika virupas (BPHS).
var naisargikaVirupa = map[ephemeris.Body]float64{
	ephemeris.Sun: 60, ephemeris.Moon: 51.43, ephemeris.Mars: 17.14,
	ephemeris.Mercury: 25.71, ephemeris.Jupiter: 34.29, ephemeris.Venus: 42.86,
	ephemeris.Saturn: 8.57,
}

func NaisargikaVirupa(b ephemeris.Body) float64 {
	return naisargikaVirupa[b]
}
