package shadbala_test

import (
	"math"
	"testing"

	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/kundali"
	"github.com/shrimlum/panchang/internal/shadbala"
)

func TestLongitudeAspectOppositionFull(t *testing.T) {
	if g := shadbala.LongitudeAspectStrength(0, 180, "Sun"); g < 0.99 {
		t.Fatalf("sun opposition got %v", g)
	}
	if g := shadbala.LongitudeAspectStrength(0, 90, "Mars"); g < 0.99 {
		t.Fatalf("mars 4th got %v", g)
	}
}

func delhiPos() map[string]kundali.PlanetInChart {
	return map[string]kundali.PlanetInChart{
		"Sun":     {Name: "Sun", Longitude: 30.389},
		"Moon":    {Name: "Moon", Longitude: 269.842},
		"Mars":    {Name: "Mars", Longitude: 324.391},
		"Mercury": {Name: "Mercury", Longitude: 14.325, Retrograde: true},
		"Jupiter": {Name: "Jupiter", Longitude: 75.761},
		"Venus":   {Name: "Venus", Longitude: 348.760},
		"Saturn":  {Name: "Saturn", Longitude: 271.528},
	}
}

func TestDrikVirupaDelhiPins(t *testing.T) {
	pos := delhiPos()
	want := map[ephemeris.Body]float64{
		ephemeris.Sun:     -22.55,
		ephemeris.Moon:    2.48,
		ephemeris.Mars:    7.25,
		ephemeris.Mercury: -21.40,
		ephemeris.Jupiter: -19.18,
		ephemeris.Venus:   -24.41,
		ephemeris.Saturn:  2.48,
	}
	for b, w := range want {
		got := shadbala.DrikVirupa(b, pos)
		if math.Abs(got-w) > 5 {
			t.Errorf("%v drik got %.2f want %.2f ±5", b, got, w)
		}
	}
}
