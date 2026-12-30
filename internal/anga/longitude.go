package anga

import (
	"fmt"
	"math"

	"github.com/shrimlum/panchang/internal/ephemeris"
)

// SignFromLongitude returns 1–12 and English sign name.
func SignFromLongitude(lon float64) (int, string) {
	lon = ephemeris.Norm360(lon)
	idx := int(math.Floor(lon / 30))
	if idx >= 12 {
		idx = 11
	}
	names := [...]string{
		"Aries", "Taurus", "Gemini", "Cancer", "Leo", "Virgo",
		"Libra", "Scorpio", "Sagittarius", "Capricorn", "Aquarius", "Pisces",
	}
	return idx + 1, names[idx]
}

// DMS splits longitude within a sign into degrees, minutes, seconds.
func DMS(lon float64) (deg, min, sec int) {
	lon = ephemeris.Norm360(lon)
	inSign := math.Mod(lon, 30)
	deg = int(math.Floor(inSign))
	frac := (inSign - float64(deg)) * 60
	min = int(math.Floor(frac))
	sec = int(math.Floor((frac - float64(min)) * 60))
	return deg, min, sec
}

// BodyName returns a display name.
func BodyName(b ephemeris.Body) string {
	switch b {
	case ephemeris.Sun:
		return "Sun"
	case ephemeris.Moon:
		return "Moon"
	case ephemeris.Mercury:
		return "Mercury"
	case ephemeris.Venus:
		return "Venus"
	case ephemeris.Mars:
		return "Mars"
	case ephemeris.Jupiter:
		return "Jupiter"
	case ephemeris.Saturn:
		return "Saturn"
	case ephemeris.Rahu:
		return "Rahu"
	case ephemeris.Ketu:
		return "Ketu"
	default:
		return fmt.Sprintf("Body(%d)", b)
	}
}
