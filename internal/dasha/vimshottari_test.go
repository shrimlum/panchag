package dasha_test

import (
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/dasha"
)

func TestVimshottariAshwini(t *testing.T) {
	birth := time.Date(1990, 1, 1, 6, 0, 0, 0, time.UTC)
	// Moon at 1° → Ashwini, Ketu mahadasha
	res, err := dasha.FromMoonLongitude(1.0, birth, birth)
	if err != nil {
		t.Fatal(err)
	}
	if res.BirthNakshatra != 1 {
		t.Fatalf("nak=%d", res.BirthNakshatra)
	}
	if res.Mahadasha.Lord != "Ketu" {
		t.Fatalf("maha=%s", res.Mahadasha.Lord)
	}
	if res.BalanceAtBirthYrs <= 0 || res.BalanceAtBirthYrs > 7 {
		t.Fatalf("balance=%v", res.BalanceAtBirthYrs)
	}
}
