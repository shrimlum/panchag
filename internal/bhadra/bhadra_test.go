package bhadra_test

import (
	"math"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/bhadra"
)

func TestSplitPurnimaPunchhaBeforeMukha(t *testing.T) {
	start := time.Date(2027, 3, 21, 10, 0, 0, 0, time.UTC)
	// 10h Vishti → D easy to reason about.
	end := start.Add(10 * time.Hour)
	parts, err := bhadra.Split(start, end, bhadra.PairShuklaPurnimaKrishna3)
	if err != nil {
		t.Fatal(err)
	}
	if !parts.Punchha.Start.Before(parts.Mukha.Start) {
		t.Fatalf("punchha should precede mukha: %+v", parts)
	}
	if !parts.Punchha.End.Equal(parts.Mukha.Start) {
		t.Fatalf("punchha should abut mukha: punchha end=%v mukha start=%v",
			parts.Punchha.End, parts.Mukha.Start)
	}
	// Punchha [0.65D, 0.75D) → 1h; Mukha [0.75D, 11/12 D) → 10h/6 ≈ 1h40m.
	wantPunchha := start.Add(65 * time.Minute * 6) // 0.65 * 10h = 6.5h
	if !parts.Punchha.Start.Equal(wantPunchha) {
		t.Fatalf("punchha start=%v want %v", parts.Punchha.Start, wantPunchha)
	}
	wantMukha := start.Add(75 * time.Minute * 6) // 0.75 * 10h = 7.5h
	if !parts.Mukha.Start.Equal(wantMukha) {
		t.Fatalf("mukha start=%v want %v", parts.Mukha.Start, wantMukha)
	}
	ratio := parts.Mukha.Duration().Seconds() / parts.Punchha.Duration().Seconds()
	if math.Abs(ratio-5.0/3.0) > 0.05 {
		t.Fatalf("mukha/punchha ratio=%v want ~5/3", ratio)
	}
}

func TestSplitEmptyVishti(t *testing.T) {
	t0 := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	if _, err := bhadra.Split(t0, t0, bhadra.PairShuklaPurnimaKrishna3); err == nil {
		t.Fatal("expected error")
	}
}
