package anga_test

import (
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/anga"
)

func TestFromLongitudes_NewMoonTithi(t *testing.T) {
	// Moon == Sun → Amavasya (tithi 30) or start of shukla — elongation 0 → Pratipada shukla idx 0
	ti, nak, yoga, kar := anga.FromLongitudes(100, 100)
	if ti.Number != 1 || ti.Paksha != "Shukla" || ti.Name != "Pratipada" {
		t.Fatalf("tithi=%+v", ti)
	}
	if nak.Number < 1 || nak.Number > 27 {
		t.Fatalf("nakshatra=%+v", nak)
	}
	if yoga.Number < 1 || yoga.Number > 27 {
		t.Fatalf("yoga=%+v", yoga)
	}
	if kar.Name == "" {
		t.Fatalf("karana empty")
	}
}

func TestFromLongitudes_FullMoon(t *testing.T) {
	ti, _, _, _ := anga.FromLongitudes(10, 190) // elong 180 → tithi 16th index = 15 → Krishna Pratipada? 
	// floor(180/12)=15 → number 16 → Krishna Pratipada
	if ti.Number != 16 || ti.Paksha != "Krishna" {
		t.Fatalf("got %+v want Krishna #16", ti)
	}
}

func TestFromLongitudes_Purnima(t *testing.T) {
	// elong just under 180 → tithi 15 Purnima
	ti, _, _, _ := anga.FromLongitudes(0, 179.9)
	if ti.Number != 15 || ti.Name != "Purnima" || ti.Paksha != "Shukla" {
		t.Fatalf("got %+v", ti)
	}
}

func TestNakshatraPada(t *testing.T) {
	// Ashwini 0–13.333; pada 2 starts at 3.333
	_, nak, _, _ := anga.FromLongitudes(0, 5.0)
	if nak.Name != "Ashwini" || nak.Pada != 2 {
		t.Fatalf("got %+v", nak)
	}
}

func TestVaraFromSunrise(t *testing.T) {
	// 2026-08-05 Wednesday in New York
	sr := time.Date(2026, 8, 5, 9, 53, 0, 0, time.UTC) // ~05:53 EDT
	v, err := anga.VaraFromSunrise(sr, "America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	if v.English != "Wednesday" || v.Sanskrit != "Budhavar" {
		t.Fatalf("got %+v", v)
	}
}

func TestSignAndDMS(t *testing.T) {
	n, name := anga.SignFromLongitude(45.5)
	if n != 2 || name != "Taurus" {
		t.Fatalf("%d %s", n, name)
	}
	d, m, s := anga.DMS(45.5)
	if d != 15 {
		t.Fatalf("deg=%d min=%d sec=%d", d, m, s)
	}
}
