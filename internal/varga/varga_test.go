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
