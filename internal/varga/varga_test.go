package varga_test

import (
	"testing"

	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/varga"
)

func TestNavamsa(t *testing.T) {
	// Aries 0° → first navamsa = Aries
	lon, err := varga.Divide(0, varga.D9)
	if err != nil {
		t.Fatal(err)
	}
	if int(lon/30) != 0 {
		t.Fatalf("lon=%v", lon)
	}
	pl, err := varga.Chart([]ephemeris.Position{{Body: ephemeris.Moon, Longitude: 45}}, varga.D1)
	if err != nil || len(pl) != 1 || pl[0].Sign != "Taurus" {
		t.Fatalf("%v %v", pl, err)
	}
}

func TestShashtiamsa(t *testing.T) {
	cases := []struct {
		name string
		lon  float64
		want int // sign index 0–11
	}{
		{"aries_0", 0, 0},        // odd: part 0 → Aries
		{"aries_0.5", 0.5, 1},    // odd: part 1 → Taurus
		{"aries_29.5", 29.5, 11}, // odd: part 59 → Pisces
		{"taurus_0", 30, 1},      // even: part 0 → Taurus
		{"taurus_0.5", 30.5, 0},  // even: part 1 → Aries
		{"taurus_1.0", 31.0, 11}, // even: part 2 → Pisces
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lon, err := varga.Divide(tc.lon, varga.D60)
			if err != nil {
				t.Fatal(err)
			}
			got := int(lon / 30)
			if got != tc.want {
				t.Fatalf("sign=%d want %d (lon=%v)", got, tc.want, lon)
			}
		})
	}
}
