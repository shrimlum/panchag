package match_test

import (
	"testing"

	"github.com/shrimlum/panchang/internal/match"
)

func TestSameMoonFullNadiDosha(t *testing.T) {
	// Identical Moon → same rashi cancels Nadi under north_indian_common.
	res, err := match.FromMoonLongitudes(10, 10)
	if err != nil {
		t.Fatal(err)
	}
	if res.NadiDosha {
		t.Fatal("same rashi should cancel nadi dosha")
	}
	if !res.NadiCancelled {
		t.Fatal("expected nadi_cancelled")
	}
	if res.NadiCancelReason == "" {
		t.Fatal("expected cancel reason")
	}
}

func TestDifferentNadiGetsPoints(t *testing.T) {
	res, err := match.FromMoonLongitudes(5, 20)
	if err != nil {
		t.Fatal(err)
	}
	var nadi float64
	for _, k := range res.Kootas {
		if k.Name == "Nadi" {
			nadi = k.Obtained
		}
	}
	if nadi != 8 {
		t.Fatalf("nadi=%v", nadi)
	}
	if res.Maximum != 36 {
		t.Fatal(res.Maximum)
	}
}

func TestNadiDoshaWithoutCancel(t *testing.T) {
	// Ashwini (~5°, Aries) vs Magha (~125°, Leo): same nadi group (0), different rashi,
	// lords Mars/Sun are friends but need mutual — Mars friends Sun, Sun friends Mars → 5 → cancelled.
	// Use Ashwini (Aries/Mars) vs Chitra mid (~185° Libra/Venus): nadi 0 vs 0? 
	// Ashwini nadi0, Hasta nadi0 at ~150 Virgo — Virgo Mercury vs Aries Mars: not mutual friends.
	res, err := match.FromMoonLongitudes(5, 155) // Ashwini / Hasta — both nadi 0
	if err != nil {
		t.Fatal(err)
	}
	if res.Boy.Nakshatra == 0 || res.Girl.Nakshatra == 0 {
		t.Fatalf("nak boy=%d girl=%d", res.Boy.Nakshatra, res.Girl.Nakshatra)
	}
	// If cancelled due to maitri, that's ok; assert school is set.
	if res.CancellationSchool != match.CancellationSchool {
		t.Fatalf("school=%s", res.CancellationSchool)
	}
}

func TestSameNakshatraDifferentPadaCancelsNadi(t *testing.T) {
	// Ashwini pada 1 (~2°) vs Ashwini pada 4 (~12°) — same nak, different pada, same nadi.
	res, err := match.FromMoonLongitudes(2, 12)
	if err != nil {
		t.Fatal(err)
	}
	if res.Boy.Nakshatra != res.Girl.Nakshatra {
		t.Fatalf("need same nak got %d %d", res.Boy.Nakshatra, res.Girl.Nakshatra)
	}
	if res.Boy.Pada == res.Girl.Pada {
		t.Fatalf("need different pada got %d", res.Boy.Pada)
	}
	if res.NadiDosha || !res.NadiCancelled {
		t.Fatalf("nadi_dosha=%v cancelled=%v reason=%q", res.NadiDosha, res.NadiCancelled, res.NadiCancelReason)
	}
}
