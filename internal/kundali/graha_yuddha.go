package kundali

import (
	"math"

	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

// War is a graha yuddha (planets within 1°).
type War struct {
	Planet1  string  `json:"planet1"`
	Planet2  string  `json:"planet2"`
	Distance float64 `json:"distance_deg"`
	Victor   string  `json:"victor"` // faster planet
}

func grahaYuddha(pos []ephemeris.Position) []War {
	var wars []War
	// Exclude Sun, Moon, Rahu, Ketu from classical graha yuddha among tara grahas.
	eligible := map[ephemeris.Body]bool{
		ephemeris.Mars: true, ephemeris.Mercury: true, ephemeris.Jupiter: true,
		ephemeris.Venus: true, ephemeris.Saturn: true,
	}
	for i := 0; i < len(pos); i++ {
		if !eligible[pos[i].Body] {
			continue
		}
		for j := i + 1; j < len(pos); j++ {
			if !eligible[pos[j].Body] {
				continue
			}
			d := math.Abs(ephemeris.DeltaAngle(pos[i].Longitude, pos[j].Longitude))
			if d >= 1 {
				continue
			}
			victor := anga.BodyName(pos[i].Body)
			if math.Abs(pos[j].Speed) > math.Abs(pos[i].Speed) {
				victor = anga.BodyName(pos[j].Body)
			}
			wars = append(wars, War{
				Planet1: anga.BodyName(pos[i].Body), Planet2: anga.BodyName(pos[j].Body),
				Distance: d, Victor: victor,
			})
		}
	}
	return wars
}
