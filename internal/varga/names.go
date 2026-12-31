package varga

import (
	"math"

	"github.com/shrimlum/panchang/internal/ephemeris"
)

var signNames = [...]string{
	"Aries", "Taurus", "Gemini", "Cancer", "Leo", "Virgo",
	"Libra", "Scorpio", "Sagittarius", "Capricorn", "Aquarius", "Pisces",
}

func signOf(lon float64) (int, string) {
	lon = ephemeris.Norm360(lon)
	idx := int(math.Floor(lon / 30))
	if idx >= 12 {
		idx = 11
	}
	return idx + 1, signNames[idx]
}

func bodyName(b ephemeris.Body) string {
	names := map[ephemeris.Body]string{
		ephemeris.Sun: "Sun", ephemeris.Moon: "Moon", ephemeris.Mars: "Mars",
		ephemeris.Mercury: "Mercury", ephemeris.Jupiter: "Jupiter", ephemeris.Venus: "Venus",
		ephemeris.Saturn: "Saturn", ephemeris.Rahu: "Rahu", ephemeris.Ketu: "Ketu",
	}
	return names[b]
}
