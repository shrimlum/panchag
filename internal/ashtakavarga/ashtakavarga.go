// Package ashtakavarga computes Bhinnashtakavarga and Sarvashtakavarga bindus.
// Tables follow the classical Parashari contributions (house offsets from each contributor).
package ashtakavarga

import (
	"fmt"

	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

// Contributor is a bindu source in ashtakavarga (7 grahas + lagna).
type Contributor string

const (
	FromSun     Contributor = "Sun"
	FromMoon    Contributor = "Moon"
	FromMars    Contributor = "Mars"
	FromMercury Contributor = "Mercury"
	FromJupiter Contributor = "Jupiter"
	FromVenus   Contributor = "Venus"
	FromSaturn  Contributor = "Saturn"
	FromLagna   Contributor = "Lagna"
)

var avBodies = []ephemeris.Body{
	ephemeris.Sun, ephemeris.Moon, ephemeris.Mars, ephemeris.Mercury,
	ephemeris.Jupiter, ephemeris.Venus, ephemeris.Saturn,
}

// PlanetBAV is one planet's Bhinnashtakavarga (bindus per rasi 1–12).
type PlanetBAV struct {
	Planet string `json:"planet"`
	Bindus [12]int `json:"bindus"` // index 0 = Aries … 11 = Pisces
	Total  int     `json:"total"`
}

// Result holds BAV per planet and SAV (sum across planets).
type Result struct {
	LagnaSign        string      `json:"lagna_sign"`
	Bhinnashtakavarga []PlanetBAV `json:"bhinnashtakavarga"`
	Sarvashtakavarga [12]int     `json:"sarvashtakavarga"`
	SAVTotal         int         `json:"sav_total"`
}

// Compute builds BAV/SAV from natal positions and lagna longitude.
func Compute(positions []ephemeris.Position, lagnaLon float64) (*Result, error) {
	signOf := map[ephemeris.Body]int{}
	for _, p := range positions {
		sn, _ := anga.SignFromLongitude(p.Longitude)
		signOf[p.Body] = sn
	}
	for _, b := range avBodies {
		if signOf[b] == 0 {
			return nil, fmt.Errorf("ashtakavarga: missing %s", anga.BodyName(b))
		}
	}
	lagnaSign, lagnaName := anga.SignFromLongitude(lagnaLon)

	out := &Result{LagnaSign: lagnaName}
	var sav [12]int
	for _, planet := range avBodies {
		var bindus [12]int
		for contrib, houses := range tables[planet] {
			fromSign := lagnaSign
			if contrib != FromLagna {
				fromSign = signOf[bodyOf(contrib)]
			}
			for _, h := range houses {
				// house h from fromSign → absolute sign
				sign := ((fromSign - 1 + h - 1) % 12) + 1
				bindus[sign-1]++
			}
		}
		total := 0
		for i, v := range bindus {
			total += v
			sav[i] += v
		}
		out.Bhinnashtakavarga = append(out.Bhinnashtakavarga, PlanetBAV{
			Planet: anga.BodyName(planet), Bindus: bindus, Total: total,
		})
	}
	out.Sarvashtakavarga = sav
	for _, v := range sav {
		out.SAVTotal += v
	}
	return out, nil
}

func bodyOf(c Contributor) ephemeris.Body {
	switch c {
	case FromSun:
		return ephemeris.Sun
	case FromMoon:
		return ephemeris.Moon
	case FromMars:
		return ephemeris.Mars
	case FromMercury:
		return ephemeris.Mercury
	case FromJupiter:
		return ephemeris.Jupiter
	case FromVenus:
		return ephemeris.Venus
	case FromSaturn:
		return ephemeris.Saturn
	default:
		return ephemeris.Sun
	}
}

// tables[planet][contributor] = house numbers (1–12) from the contributor that give a bindu.
// Source: BPHS Ch.66 (Parashari); totals Sun48 Moon49 Mars39 Mercury54 Jupiter56 Venus52 Saturn39 = SAV 337.
var tables = map[ephemeris.Body]map[Contributor][]int{
	ephemeris.Sun: {
		FromSun: {1, 2, 4, 7, 8, 9, 10, 11}, FromMoon: {3, 6, 10, 11},
		FromMars: {1, 2, 4, 7, 8, 9, 10, 11}, FromMercury: {3, 5, 6, 9, 10, 11, 12},
		FromJupiter: {5, 6, 9, 11}, FromVenus: {6, 7, 12},
		FromSaturn: {1, 2, 4, 7, 8, 9, 10, 11}, FromLagna: {3, 4, 6, 10, 11, 12},
	},
	ephemeris.Moon: {
		FromSun: {3, 6, 7, 8, 10, 11}, FromMoon: {1, 3, 6, 7, 9, 10, 11},
		FromMars: {2, 3, 5, 6, 10, 11}, FromMercury: {1, 3, 4, 5, 7, 8, 10, 11},
		FromJupiter: {1, 2, 4, 7, 8, 10, 11}, FromVenus: {3, 4, 5, 7, 9, 10, 11},
		FromSaturn: {3, 5, 6, 11}, FromLagna: {3, 6, 10, 11},
	},
	ephemeris.Mars: {
		FromSun: {3, 5, 6, 10, 11}, FromMoon: {3, 6, 11},
		FromMars: {1, 2, 4, 7, 8, 10, 11}, FromMercury: {3, 5, 6, 11},
		FromJupiter: {6, 10, 11, 12}, FromVenus: {6, 8, 11, 12},
		FromSaturn: {1, 4, 7, 8, 9, 10, 11}, FromLagna: {1, 3, 6, 10, 11},
	},
	ephemeris.Mercury: {
		FromSun: {5, 6, 9, 11, 12}, FromMoon: {2, 4, 6, 8, 10, 11},
		FromMars: {1, 2, 4, 7, 8, 9, 10, 11}, FromMercury: {1, 3, 5, 6, 9, 10, 11, 12},
		FromJupiter: {6, 8, 11, 12}, FromVenus: {1, 2, 3, 4, 5, 8, 9, 11},
		FromSaturn: {1, 2, 4, 7, 8, 9, 10, 11}, FromLagna: {1, 2, 4, 6, 8, 10, 11},
	},
	ephemeris.Jupiter: {
		FromSun: {1, 2, 3, 4, 7, 8, 9, 10, 11}, FromMoon: {2, 5, 7, 9, 11},
		FromMars: {1, 2, 4, 7, 8, 10, 11}, FromMercury: {1, 2, 4, 5, 6, 9, 10, 11},
		FromJupiter: {1, 2, 3, 4, 7, 8, 10, 11}, FromVenus: {2, 5, 6, 9, 10, 11},
		FromSaturn: {3, 5, 6, 12}, FromLagna: {1, 2, 4, 5, 6, 7, 9, 10, 11},
	},
	ephemeris.Venus: {
		FromSun: {8, 11, 12}, FromMoon: {1, 2, 3, 4, 5, 8, 9, 11, 12},
		FromMars: {3, 4, 6, 9, 11, 12}, FromMercury: {3, 5, 6, 9, 11},
		FromJupiter: {5, 8, 9, 10, 11}, FromVenus: {1, 2, 3, 4, 5, 8, 9, 10, 11},
		FromSaturn: {3, 4, 5, 8, 9, 10, 11}, FromLagna: {1, 2, 3, 4, 5, 8, 9, 11},
	},
	ephemeris.Saturn: {
		FromSun: {1, 2, 4, 7, 8, 10, 11}, FromMoon: {3, 6, 11},
		FromMars: {3, 5, 6, 10, 11, 12}, FromMercury: {6, 8, 9, 10, 11, 12},
		FromJupiter: {5, 6, 11, 12}, FromVenus: {6, 11, 12},
		FromSaturn: {3, 5, 6, 11}, FromLagna: {1, 3, 4, 6, 10, 11},
	},
}
