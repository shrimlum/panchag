package match_test

import (
	"strings"
	"testing"

	"github.com/shrimlum/panchang/internal/kundali"
	"github.com/shrimlum/panchang/internal/match"
)

func TestMoonLongitudeFromChart(t *testing.T) {
	t.Parallel()
	chart := &kundali.Chart{Planets: []kundali.PlanetInChart{{Name: "Sun", Longitude: 1}, {Name: "Moon", Longitude: 123.4}}}
	lon, err := match.MoonLongitudeFromChart(chart)
	if err != nil || lon != 123.4 {
		t.Fatalf("lon=%v err=%v", lon, err)
	}
	_, err = match.MoonLongitudeFromChart(&kundali.Chart{})
	if err == nil || !strings.Contains(err.Error(), "moon not found") {
		t.Fatalf("err=%v", err)
	}
}
