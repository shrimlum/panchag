package shadbala

import (
	"math"

	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/kundali"
)

var naturalBenefic = map[string]bool{
	"Jupiter": true, "Venus": true, "Mercury": true, "Moon": true,
}
var naturalMalefic = map[string]bool{
	"Saturn": true, "Mars": true, "Sun": true,
}

// Special full aspects: Mars 4,8; Jupiter 5,9; Saturn 3,10; all have 7.
func aspectStrength(fromHouse, toHouse int, aspector string) float64 {
	diff := ((toHouse-fromHouse+12)%12) + 1
	if diff == 7 {
		return 1.0
	}
	switch aspector {
	case "Mars":
		if diff == 4 || diff == 8 {
			return 1.0
		}
	case "Jupiter":
		if diff == 5 || diff == 9 {
			return 1.0
		}
	case "Saturn":
		if diff == 3 || diff == 10 {
			return 1.0
		}
	}
	// Partial: grade by house distance (simplified 0.25–0.75 for nearby)
	if diff == 3 || diff == 10 {
		return 0.25
	}
	if diff == 4 || diff == 8 {
		return 0.5
	}
	if diff == 5 || diff == 9 {
		return 0.75
	}
	return 0
}

// DrikVirupa: (benefic aspects − malefic aspects) / 4 in virupa scale (aspect unit × 60 / 4).
func DrikVirupa(b ephemeris.Body, posBy map[string]kundali.PlanetInChart) float64 {
	me := posBy[anga.BodyName(b)]
	var ben, mal float64
	for name, p := range posBy {
		if name == me.Name || name == "Rahu" || name == "Ketu" {
			continue
		}
		str := aspectStrength(p.House, me.House, name)
		if str <= 0 {
			continue
		}
		if naturalBenefic[name] {
			ben += str
		}
		if naturalMalefic[name] {
			mal += str
		}
	}
	// Each full aspect ≈ 60 virupa before /4 → contribute 15 virupa per full aspect net.
	net := (ben - mal) * 15
	if net > 60 {
		net = 60
	}
	if net < -60 {
		net = -60
	}
	return net
}

// AspectOnBhavaVirupa: net aspect strength on a house (for Bhava Bala).
func AspectOnBhavaVirupa(house int, posBy map[string]kundali.PlanetInChart) float64 {
	var ben, mal float64
	for name, p := range posBy {
		if name == "Rahu" || name == "Ketu" {
			continue
		}
		str := aspectStrength(p.House, house, name)
		if str <= 0 {
			continue
		}
		if naturalBenefic[name] {
			ben += str
		}
		if naturalMalefic[name] {
			mal += str
		}
	}
	net := (ben - mal) * 15
	return math.Max(-60, math.Min(60, net))
}
