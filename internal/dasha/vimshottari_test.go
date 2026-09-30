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

func TestVimshottariTreeFullKetuAshwini(t *testing.T) {
	birth := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	r, err := dasha.FromMoonLongitude(0, birth, birth)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Mahadashas) == 0 {
		t.Fatal("empty mahadashas tree")
	}
	first := r.Mahadashas[0]
	if first.Lord != "Ketu" {
		t.Fatalf("first maha=%s", first.Lord)
	}
	mahaDays := first.End.Sub(first.Start).Hours() / 24
	wantMahaDays := 7.0 * 365.2425
	if math.Abs(mahaDays-wantMahaDays) > 0.05 {
		t.Fatalf("ketu maha days=%v want %v", mahaDays, wantMahaDays)
	}
	if len(first.Children) != 9 {
		t.Fatalf("antars=%d want 9", len(first.Children))
	}
	if first.Children[0].Lord != "Ketu" {
		t.Fatalf("first antar=%s", first.Children[0].Lord)
	}
	for i, antar := range first.Children {
		if len(antar.Children) != 9 {
			t.Fatalf("antar[%d] pratyantars=%d want 9", i, len(antar.Children))
		}
	}
	samplePraty := first.Children[0].Children[0]
	if len(samplePraty.Children) != 9 {
		t.Fatalf("sookshmas=%d want 9", len(samplePraty.Children))
	}
	// Ketu–Ketu–Ketu full pratyantar years = 7*(7/120)*(7/120)
	fullPraty := 7.0 * (7.0 / 120.0) * (7.0 / 120.0)
	firstSook := samplePraty.Children[0]
	if firstSook.Lord != "Ketu" {
		t.Fatalf("first sookshma=%s", firstSook.Lord)
	}
	wantSookDays := fullPraty * (7.0 / 120.0) * 365.2425
	gotSook := firstSook.End.Sub(firstSook.Start).Hours() / 24
	if math.Abs(gotSook-wantSookDays) > 0.05 {
		t.Fatalf("sookshma days=%v want %v", gotSook, wantSookDays)
	}
	if r.Sookshmadasha.Lord == "" {
		t.Fatal("missing current sookshmadasha")
	}
	if r.Sookshmadasha.Lord != firstSook.Lord ||
		!r.Sookshmadasha.Start.Equal(firstSook.Start) ||
		!r.Sookshmadasha.End.Equal(firstSook.End) {
		t.Fatalf("current sookshma %+v != tree leaf %+v", r.Sookshmadasha, firstSook)
	}
}

func TestVimshottariTreePartialSunOpensAtRahu(t *testing.T) {
	birth := time.Date(1990, 5, 15, 4, 45, 0, 0, time.UTC)
	lon := 20*nakW + (1-4.6285067343861375/6.0)*nakW
	r, err := dasha.FromMoonLongitude(lon, birth, birth)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Mahadashas) == 0 || r.Mahadashas[0].Lord != "Sun" {
		t.Fatalf("first maha=%v", r.Mahadashas)
	}
	antars := r.Mahadashas[0].Children
	if len(antars) == 0 || antars[0].Lord != "Rahu" {
		t.Fatalf("first antar=%v want Rahu", antars)
	}
	days := antars[0].End.Sub(antars[0].Start).Hours() / 24
	if days < 240 || days > 255 {
		t.Fatalf("Sun-Rahu remaining days=%v want ~248", days)
	}
	if len(antars[0].Children) == 0 {
		t.Fatal("expected pratyantars under clipped Rahu antar")
	}
	if len(antars[0].Children[0].Children) == 0 {
		t.Fatal("expected sookshmas under pratyantar")
	}
}

func TestVimshottariTreeCycleBound(t *testing.T) {
	birth := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	r, err := dasha.FromMoonLongitude(0, birth, birth)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Mahadashas) == 0 {
		t.Fatal("empty tree")
	}
	// Full Ketu from birth → virtual start = birth; cycle ends birth+120y.
	wantEnd := birth.Add(time.Duration(120.0 * 365.2425 * float64(24*time.Hour)))
	last := r.Mahadashas[len(r.Mahadashas)-1]
	if math.Abs(last.End.Sub(wantEnd).Hours()) > 1 {
		t.Fatalf("cycle end=%v want %v", last.End, wantEnd)
	}
}

func TestVimshottariTreeCurrentPathMatchesNodes(t *testing.T) {
	birth := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	at := birth.AddDate(1, 6, 0)
	r, err := dasha.FromMoonLongitude(0, birth, at)
	if err != nil {
		t.Fatal(err)
	}
	maha := findNodeCovering(r.Mahadashas, at)
	if maha == nil {
		t.Fatal("no maha covering at")
	}
	if r.Mahadasha.Lord != maha.Lord || !r.Mahadasha.Start.Equal(maha.Start) {
		t.Fatalf("maha path %+v != node %+v", r.Mahadasha, maha)
	}
	antar := findNodeCovering(maha.Children, at)
	if antar == nil || r.Antardasha.Lord != antar.Lord {
		t.Fatalf("antar path %+v != node %v", r.Antardasha, antar)
	}
	praty := findNodeCovering(antar.Children, at)
	if praty == nil || r.Pratyantardasha.Lord != praty.Lord {
		t.Fatalf("praty path %+v != node %v", r.Pratyantardasha, praty)
	}
	sook := findNodeCovering(praty.Children, at)
	if sook == nil || r.Sookshmadasha.Lord != sook.Lord {
		t.Fatalf("sook path %+v != node %v", r.Sookshmadasha, sook)
	}
}

func findNodeCovering(nodes []dasha.Node, at time.Time) *dasha.Node {
	for i := range nodes {
		n := &nodes[i]
		if (at.Equal(n.Start) || at.After(n.Start)) && at.Before(n.End) {
			return n
		}
		if i == len(nodes)-1 && at.Equal(n.End) {
			return n
		}
	}
	return nil
}
