package ashtakavarga

import (
	"fmt"

	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/kundali"
)

// BodyFromName maps a classical graha name to an ephemeris body.
func BodyFromName(name string) (ephemeris.Body, error) {
	switch name {
	case "Sun":
		return ephemeris.Sun, nil
	case "Moon":
		return ephemeris.Moon, nil
	case "Mars":
		return ephemeris.Mars, nil
	case "Mercury":
		return ephemeris.Mercury, nil
	case "Jupiter":
		return ephemeris.Jupiter, nil
	case "Venus":
		return ephemeris.Venus, nil
	case "Saturn":
		return ephemeris.Saturn, nil
	case "Rahu":
		return ephemeris.Rahu, nil
	case "Ketu":
		return ephemeris.Ketu, nil
	default:
		return 0, fmt.Errorf("ashtakavarga: unknown planet name %q", name)
	}
}

// ComputeFromChart builds BAV/SAV from a janma kundali chart.
func ComputeFromChart(chart *kundali.Chart) (*Result, error) {
	if chart == nil {
		return nil, fmt.Errorf("ashtakavarga: nil chart")
	}
	pos := make([]ephemeris.Position, 0, len(chart.Planets))
	for _, p := range chart.Planets {
		body, err := BodyFromName(p.Name)
		if err != nil {
			return nil, err
		}
		pos = append(pos, ephemeris.Position{
			Body: body, Longitude: p.Longitude, Speed: p.Speed, Retrograde: p.Retrograde,
		})
	}
	return Compute(pos, chart.Lagna)
}
