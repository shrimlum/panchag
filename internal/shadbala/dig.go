package shadbala

import (
	"math"

	"github.com/shrimlum/panchang/internal/ephemeris"
)

// Digbala peaks in house: Sun/Mars 10, Moon/Venus 4, Mercury/Jupiter 7, Saturn 1.
var digPeakHouse = map[ephemeris.Body]int{
	ephemeris.Sun: 10, ephemeris.Mars: 10,
	ephemeris.Moon: 4, ephemeris.Venus: 4,
	ephemeris.Mercury: 7, ephemeris.Jupiter: 7,
	ephemeris.Saturn: 1,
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

// DigVirupa for a graha: weak point = madhya of peak+6 house.
func DigVirupa(b ephemeris.Body, planetLon, lagnaLon float64) float64 {
	peak := digPeakHouse[b]
	weakHouse := ((peak-1+6)%12) + 1
	weak := HouseMadhyaLongitude(lagnaLon, weakHouse)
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
