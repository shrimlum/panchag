package shadbala

import (
	"math"

	"github.com/shrimlum/panchang/internal/ephemeris"
)

// Digbala peaks: Sun/Mars 10 (MC), Moon/Venus 4 (IC), Mercury/Jupiter 1 (Asc), Saturn 7 (Desc).
var digPeakHouse = map[ephemeris.Body]int{
	ephemeris.Sun: 10, ephemeris.Mars: 10,
	ephemeris.Moon: 4, ephemeris.Venus: 4,
	ephemeris.Mercury: 1, ephemeris.Jupiter: 1,
	ephemeris.Saturn: 7,
}

// DigVirupaFromLongitudes: Dig = arc_from_weak / 3 (0–60). At peak (180° from weak) → 60.
func DigVirupaFromLongitudes(planetLon, weakLon float64) float64 {
	arc := shortestArc(planetLon, weakLon)
	return ClampVirupa(arc / 3)
}

// HouseMadhyaLongitude is the mid-point of a whole-sign house from lagna.
func HouseMadhyaLongitude(lagnaLon float64, house int) float64 {
	lagnaSignStart := float64(int(norm360(lagnaLon)/30)) * 30
	start := norm360(lagnaSignStart + float64(house-1)*30)
	return norm360(start + 15)
}

// digPeakLongitude returns the directional peak longitude from Asc/MC angles.
func digPeakLongitude(b ephemeris.Body, asc, mc float64) float64 {
	switch digPeakHouse[b] {
	case 1:
		return norm360(asc)
	case 4:
		return norm360(mc + 180) // IC
	case 7:
		return norm360(asc + 180) // Desc
	case 10:
		return norm360(mc)
	default:
		return norm360(asc)
	}
}

// DigVirupa for a graha using real Asc/Desc/MC/IC (weak = peak + 180°).
func DigVirupa(b ephemeris.Body, planetLon, asc, mc float64) float64 {
	peak := digPeakLongitude(b, asc, mc)
	weak := norm360(peak + 180)
	return DigVirupaFromLongitudes(planetLon, weak)
}

// DigVirupaBhava: Digbala of bhava madhya vs Desc (7th madhya) — Lagna strong, 7th weak.
func DigVirupaBhava(lagnaLon float64, house int) float64 {
	madhya := HouseMadhyaLongitude(lagnaLon, house)
	weak := HouseMadhyaLongitude(lagnaLon, 7)
	return DigVirupaFromLongitudes(madhya, weak)
}

// DeclinationApprox returns equatorial declination from tropical ecliptic longitude (lat≈0).
func DeclinationApprox(tropicalLon, obliquity float64) float64 {
	rad := math.Pi / 180
	return math.Asin(math.Sin(obliquity*rad)*math.Sin(tropicalLon*rad)) / rad
}
