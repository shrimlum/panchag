package match

import (
	"fmt"

	"github.com/shrimlum/panchang/internal/kundali"
)

// MoonLongitudeFromChart returns the Moon sidereal longitude from a chart.
func MoonLongitudeFromChart(chart *kundali.Chart) (float64, error) {
	if chart == nil {
		return 0, fmt.Errorf("match: nil chart")
	}
	for _, p := range chart.Planets {
		if p.Name == "Moon" {
			return p.Longitude, nil
		}
	}
	return 0, fmt.Errorf("match: moon not found")
}

// FromCharts scores Ashta Koota from two janma charts.
func FromCharts(boy, girl *kundali.Chart) (*Result, error) {
	boyMoon, err := MoonLongitudeFromChart(boy)
	if err != nil {
		return nil, fmt.Errorf("boy: %w", err)
	}
	girlMoon, err := MoonLongitudeFromChart(girl)
	if err != nil {
		return nil, fmt.Errorf("girl: %w", err)
	}
	return FromMoonLongitudes(boyMoon, girlMoon)
}
