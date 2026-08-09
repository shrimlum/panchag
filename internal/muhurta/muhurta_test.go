package muhurta_test

import (
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/muhurta"
)

func TestCoreWednesday(t *testing.T) {
	sr := time.Date(2026, 8, 5, 10, 0, 0, 0, time.UTC)
	ss := sr.Add(14 * time.Hour)
	nsr := ss.Add(10 * time.Hour)
	wins := muhurta.Core(sr, ss, time.Wednesday, nsr)
	if len(wins) != 6 {
		t.Fatalf("len=%d", len(wins))
	}
	names := map[string]bool{}
	for _, w := range wins {
		names[w.Name] = true
		if !w.Interval.End.After(w.Interval.Start) {
			t.Fatalf("bad interval %+v", w)
		}
	}
	for _, n := range []string{"Rahu Kalam", "Yamaganda", "Gulika", "Brahma Muhurta", "Abhijit", "Nishita"} {
		if !names[n] {
			t.Fatalf("missing %s", n)
		}
	}
}

func TestNishita(t *testing.T) {
	ss := time.Date(2026, 9, 4, 18, 39, 0, 0, time.UTC)
	nsr := time.Date(2026, 9, 5, 6, 1, 0, 0, time.UTC)
	w, ok := muhurta.Nishita(ss, nsr)
	if !ok {
		t.Fatal("expected nishita")
	}
	night := nsr.Sub(ss)
	mid := ss.Add(night / 2)
	half := night / 30
	if !w.Start.Equal(mid.Add(-half)) || !w.End.Equal(mid.Add(half)) {
		t.Fatalf("window=%v–%v mid=%v half=%v", w.Start, w.End, mid, half)
	}
	if w.End.Sub(w.Start) != night/15 {
		t.Fatalf("len=%v want %v", w.End.Sub(w.Start), night/15)
	}
}

func TestDayParts(t *testing.T) {
	sr := time.Date(2026, 1, 1, 6, 0, 0, 0, time.UTC)
	ss := time.Date(2026, 1, 1, 18, 0, 0, 0, time.UTC)
	parts := muhurta.DayParts(sr, ss, 8)
	if len(parts) != 8 {
		t.Fatal(len(parts))
	}
	if parts[0].Start != sr || parts[7].End != ss {
		t.Fatalf("%v %v", parts[0], parts[7])
	}
}
