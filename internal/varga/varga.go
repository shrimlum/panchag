// Package varga computes Vedic divisional charts from sidereal longitudes.
package varga

import (
	"fmt"
	"math"

	"github.com/shrimlum/panchang/internal/ephemeris"
)

// ChartID identifies a divisional chart.
type ChartID string

const (
	D1  ChartID = "D1"
	D2  ChartID = "D2"
	D3  ChartID = "D3"
	D7  ChartID = "D7"
	D9  ChartID = "D9"
	D10 ChartID = "D10"
	D12 ChartID = "D12"
	D30 ChartID = "D30"
	D60 ChartID = "D60"
)

// Placement is a body in a varga sign.
type Placement struct {
	Body       string  `json:"body"`
	Sign       string  `json:"sign"`
	SignNumber int     `json:"sign_number"`
	Longitude  float64 `json:"longitude"`
}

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

// Divide maps a D1 longitude into a varga longitude (start of varga sign).
func Divide(lon float64, chart ChartID) (float64, error) {
	lon = ephemeris.Norm360(lon)
	sign := int(math.Floor(lon / 30)) // 0–11
	posInSign := math.Mod(lon, 30)

	switch chart {
	case D1:
		return lon, nil
	case D2: // Hora (Parashara)
		half := 0
		if posInSign >= 15 {
			half = 1
		}
		odd := sign%2 == 0 // Aries index 0 = odd sign number 1
		var vargaSign int
		if odd {
			if half == 0 {
				vargaSign = 4 // Leo
			} else {
				vargaSign = 3 // Cancer
			}
		} else {
			if half == 0 {
				vargaSign = 3
			} else {
				vargaSign = 4
			}
		}
		return float64(vargaSign) * 30, nil
	case D3: // Drekkana: each 10° → same, 5th, 9th from sign
		part := int(math.Floor(posInSign / 10))
		vargaSign := (sign + part*4) % 12
		return float64(vargaSign) * 30, nil
	case D7: // Saptamsa
		part := int(math.Floor(posInSign / (30.0 / 7)))
		if part > 6 {
			part = 6
		}
		var start int
		if sign%2 == 0 { // odd sign number
			start = sign
		} else {
			start = (sign + 6) % 12
		}
		return float64((start+part)%12) * 30, nil
	case D9: // Navamsa: each 3°20' ; movable/fixed/dual start rules
		part := int(math.Floor(posInSign / (30.0 / 9)))
		if part > 8 {
			part = 8
		}
		var start int
		switch sign % 3 {
		case 0: // movable (Aries, Cancer, …)
			start = sign
		case 1: // fixed
			start = (sign + 8) % 12
		default: // dual
			start = (sign + 4) % 12
		}
		return float64((start+part)%12) * 30, nil
	case D10: // Dasamsa
		part := int(math.Floor(posInSign / 3))
		if part > 9 {
			part = 9
		}
		var start int
		if sign%2 == 0 {
			start = sign
		} else {
			start = (sign + 8) % 12
		}
		return float64((start+part)%12) * 30, nil
	case D12: // Dwadasamsa: each 2.5° from same sign
		part := int(math.Floor(posInSign / 2.5))
		if part > 11 {
			part = 11
		}
		return float64((sign+part)%12) * 30, nil
	case D30: // Trimsamsa (simplified unequal parts mapped to signs)
		var vargaSign int
		odd := sign%2 == 0
		switch {
		case posInSign < 5:
			if odd {
				vargaSign = 0 // Aries/Mars
			} else {
				vargaSign = 1 // Taurus/Venus
			}
		case posInSign < 10:
			if !odd {
				vargaSign = 5 // Virgo/Mercury
			} else {
				vargaSign = 10 // Aquarius/Saturn-ish mapping simplified
			}
		case posInSign < 18:
			if odd {
				vargaSign = 5
			} else {
				vargaSign = 10
			}
		case posInSign < 25:
			if odd {
				vargaSign = 2 // Gemini
			} else {
				vargaSign = 8 // Sagittarius
			}
		default:
			if odd {
				vargaSign = 8
			} else {
				vargaSign = 2
			}
		}
		return float64(vargaSign) * 30, nil
	case D60: // Shashtiamsa: 0.5° parts; odd forward, even reverse from same sign
		part := int(math.Floor(posInSign / 0.5))
		if part > 59 {
			part = 59
		}
		var vargaSign int
		if sign%2 == 0 { // odd rasi number
			vargaSign = (sign + part) % 12
		} else {
			vargaSign = ((sign-part)%12 + 12) % 12
		}
		return float64(vargaSign) * 30, nil
	default:
		return 0, fmt.Errorf("unsupported varga %s", chart)
	}
}

// Chart builds placements for all bodies in a varga.
func Chart(positions []ephemeris.Position, chart ChartID) ([]Placement, error) {
	out := make([]Placement, 0, len(positions))
	for _, p := range positions {
		vlon, err := Divide(p.Longitude, chart)
		if err != nil {
			return nil, err
		}
		sn, name := signOf(vlon)
		out = append(out, Placement{
			Body: bodyName(p.Body), Sign: name, SignNumber: sn, Longitude: vlon,
		})
	}
	return out, nil
}

func bodyName(b ephemeris.Body) string {
	names := map[ephemeris.Body]string{
		ephemeris.Sun: "Sun", ephemeris.Moon: "Moon", ephemeris.Mars: "Mars",
		ephemeris.Mercury: "Mercury", ephemeris.Jupiter: "Jupiter", ephemeris.Venus: "Venus",
		ephemeris.Saturn: "Saturn", ephemeris.Rahu: "Rahu", ephemeris.Ketu: "Ketu",
	}
	return names[b]
}
