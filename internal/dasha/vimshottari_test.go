package dasha_test

import (
	"math"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/dasha"
)

const nakW = 360.0 / 27.0

func TestVimshottariAshwini(t *testing.T) {
	birth := time.Date(1990, 1, 1, 6, 0, 0, 0, time.UTC)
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

func TestVimshottariPartialMahaAntarClassical(t *testing.T) {
	birth := time.Date(1990, 5, 15, 4, 45, 0, 0, time.UTC)
	// Moon in nak 21 (Uttara Ashadha / Sun) with ~4.6285 y balance of 6 y Sun.
	lon := 20*nakW + (1-4.6285067343861375/6.0)*nakW
	r, err := dasha.FromMoonLongitude(lon, birth, birth)
	if err != nil {
		t.Fatal(err)
	}
	if r.Mahadasha.Lord != "Sun" {
		t.Fatalf("maha=%s", r.Mahadasha.Lord)
	}
	if math.Abs(r.BalanceAtBirthYrs-4.6285067343861375) > 1e-4 {
		t.Fatalf("balance=%v", r.BalanceAtBirthYrs)
	}
	// Elapsed ~1.37 y into full Sun maha → classical antar is Rahu (not Sun).
	if r.Antardasha.Lord != "Rahu" {
		t.Fatalf("antar=%s want Rahu (classical remaining-balance)", r.Antardasha.Lord)
	}
	// Remaining in Sun–Rahu ≈ 0.6785 y ≈ 248 d
	days := r.Antardasha.End.Sub(r.Antardasha.Start).Hours() / 24
	if days < 240 || days > 255 {
		t.Fatalf("Sun-Rahu remaining days=%v want ~248", days)
	}
}

func TestVimshottariFullMahaAntarStartsWithLord(t *testing.T) {
	birth := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	// Exact start of Ashwini → full 7 y Ketu; first antar Ketu–Ketu
	r, err := dasha.FromMoonLongitude(0, birth, birth)
	if err != nil {
		t.Fatal(err)
	}
	if r.Antardasha.Lord != "Ketu" {
		t.Fatalf("antar=%s", r.Antardasha.Lord)
	}
	wantDays := (7.0 * 7.0 / 120.0) * 365.2425
	got := r.Antardasha.End.Sub(r.Antardasha.Start).Hours() / 24
	if math.Abs(got-wantDays) > 0.05 {
		t.Fatalf("days=%v want %v", got, wantDays)
	}
}

func TestVimshottariProgressesAtFuture(t *testing.T) {
	birth := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	at := birth.AddDate(8, 0, 0)
	r, err := dasha.FromMoonLongitude(0, birth, at)
	if err != nil {
		t.Fatal(err)
	}
	if r.Mahadasha.Lord != "Venus" {
		t.Fatalf("maha=%s want Venus", r.Mahadasha.Lord)
	}
}
