package shadbala_test

import (
	"testing"

	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/shadbala"
)

func TestDrekkanaGenderNoEvenFlip(t *testing.T) {
	// Males never flip: Sun at Taurus 0.39° (even, 1st) — Drik awards 15.
	if got := shadbala.DrekkanaVirupa(ephemeris.Sun, 30.39); got != 15 {
		t.Fatalf("Sun Taurus 1st drekkana got %v want 15", got)
	}
	// Females flip on even signs: Venus Pisces 18.76° (2nd) → 0.
	if got := shadbala.DrekkanaVirupa(ephemeris.Venus, 348.76); got != 0 {
		t.Fatalf("Venus Pisces 2nd got %v want 0", got)
	}
	// Moon dual-sign 3rd drekkana still awarded (Sag 29.84°).
	if got := shadbala.DrekkanaVirupa(ephemeris.Moon, 269.84); got != 15 {
		t.Fatalf("Moon Sag 3rd got %v want 15", got)
	}
}
