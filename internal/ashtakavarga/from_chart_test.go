package ashtakavarga_test

import (
	"strings"
	"testing"

	"github.com/shrimlum/panchang/internal/ashtakavarga"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/kundali"
)

func TestBodyFromName(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		want ephemeris.Body
		ok   bool
	}{
		{"Sun", ephemeris.Sun, true},
		{"Moon", ephemeris.Moon, true},
		{"Pluto", 0, false},
		{"", 0, false},
		{"sun", 0, false},
	}
	for _, tc := range cases {
		got, err := ashtakavarga.BodyFromName(tc.name)
		if tc.ok {
			if err != nil || got != tc.want {
				t.Fatalf("%q: got %v err=%v", tc.name, got, err)
			}
			continue
		}
		if err == nil {
			t.Fatalf("%q: expected error", tc.name)
		}
	}
}

func TestComputeFromChartRejectsUnknownPlanet(t *testing.T) {
	t.Parallel()
	chart := &kundali.Chart{
		Lagna: 15,
		Planets: []kundali.PlanetInChart{
			{Name: "Sun", Longitude: 10},
			{Name: "UnknownGraha", Longitude: 20},
		},
	}
	_, err := ashtakavarga.ComputeFromChart(chart)
	if err == nil || !strings.Contains(err.Error(), "unknown planet") {
		t.Fatalf("err=%v", err)
	}
}

func TestComputeFromChartOK(t *testing.T) {
	t.Parallel()
	chart := &kundali.Chart{
		Lagna: 15,
		Planets: []kundali.PlanetInChart{
			{Name: "Sun", Longitude: 10},
			{Name: "Moon", Longitude: 40},
			{Name: "Mars", Longitude: 80},
			{Name: "Mercury", Longitude: 100},
			{Name: "Jupiter", Longitude: 200},
			{Name: "Venus", Longitude: 250},
			{Name: "Saturn", Longitude: 300},
		},
	}
	res, err := ashtakavarga.ComputeFromChart(chart)
	if err != nil {
		t.Fatal(err)
	}
	if res.SAVTotal != 337 {
		t.Fatalf("SAV=%d", res.SAVTotal)
	}
}
