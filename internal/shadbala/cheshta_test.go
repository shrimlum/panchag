package shadbala_test

import (
	"math"
	"testing"

	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/shadbala"
)

func TestCheshtaSunMoonPassthrough(t *testing.T) {
	if g := shadbala.CheshtaVirupa(ephemeris.Sun, 0, 0, 0, 48); math.Abs(g-48) > 0.01 {
		t.Fatalf("sun cheshta %v", g)
	}
	if g := shadbala.CheshtaVirupa(ephemeris.Moon, 0, 0, 0, 40); math.Abs(g-40) > 0.01 {
		t.Fatalf("moon cheshta %v", g)
	}
}

func TestCheshtaMercurySeeghrocha(t *testing.T) {
	// helio==aphelion → 0
	if g := shadbala.CheshtaVirupa(ephemeris.Mercury, 15, 15, 15, 0); g != 0 {
		t.Fatalf("merc at seeghrocha got %v want 0", g)
	}
	// helio 90° from aphelion → 30
	if g := shadbala.CheshtaVirupa(ephemeris.Mercury, 90, 90, 0, 0); math.Abs(g-30) > 0.01 {
		t.Fatalf("merc kendra90 got %v want 30", g)
	}
}

func TestCheshtaOuterUnreduced(t *testing.T) {
	// avg 0, sun 0 → 0; avg 180 from sun → 60
	if g := shadbala.CheshtaVirupa(ephemeris.Mars, 180, 180, 0, 0); math.Abs(g-60) > 0.01 {
		t.Fatalf("mars opp got %v", g)
	}
}
