package muhurta_test

import (
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/muhurta"
)

func TestChoghadiyaAndHora(t *testing.T) {
	sr := time.Date(2026, 8, 5, 10, 0, 0, 0, time.UTC)
	ss := sr.Add(14 * time.Hour)
	ns := sr.Add(24 * time.Hour)
	ch := muhurta.Choghadiya(sr, ss, ns, time.Wednesday)
	if len(ch) != 16 {
		t.Fatalf("choghadiya len=%d", len(ch))
	}
	dayCount := 0
	for _, s := range ch {
		if s.Daytime {
			dayCount++
		}
		if !s.End.After(s.Start) {
			t.Fatalf("%+v", s)
		}
	}
	if dayCount != 8 {
		t.Fatalf("day slots=%d", dayCount)
	}
	if !ch[6].KaalVela {
		t.Fatal("expected kaal_vela on day index 6")
	}
	if !ch[7].VaarVela {
		t.Fatal("expected vaar_vela on day index 7")
	}
	if !ch[8+4].KaalRatri {
		t.Fatal("expected kaal_ratri on night index 4")
	}
	h := muhurta.Hora(sr, ss, ns, time.Wednesday)
	if len(h) != 24 {
		t.Fatalf("hora len=%d", len(h))
	}
	if h[0].Lord != "Mercury" { // Wednesday
		t.Fatalf("first lord=%s", h[0].Lord)
	}
}
