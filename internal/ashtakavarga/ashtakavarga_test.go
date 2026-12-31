package ashtakavarga_test

import (
	"testing"

	"github.com/shrimlum/panchang/internal/ashtakavarga"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

func TestComputeTotals(t *testing.T) {
	pos := []ephemeris.Position{
		{Body: ephemeris.Sun, Longitude: 10},
		{Body: ephemeris.Moon, Longitude: 40},
		{Body: ephemeris.Mars, Longitude: 80},
		{Body: ephemeris.Mercury, Longitude: 100},
		{Body: ephemeris.Jupiter, Longitude: 200},
		{Body: ephemeris.Venus, Longitude: 250},
		{Body: ephemeris.Saturn, Longitude: 300},
	}
	res, err := ashtakavarga.Compute(pos, 15)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{
		"Sun": 48, "Moon": 49, "Mars": 39, "Mercury": 54,
		"Jupiter": 56, "Venus": 52, "Saturn": 39,
	}
	for _, b := range res.Bhinnashtakavarga {
		if b.Total != want[b.Planet] {
			t.Fatalf("%s total=%d want %d", b.Planet, b.Total, want[b.Planet])
		}
	}
	if res.SAVTotal != 337 {
		t.Fatalf("SAV total=%d want 337", res.SAVTotal)
	}
}
