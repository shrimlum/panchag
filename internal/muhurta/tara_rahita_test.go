package muhurta_test

import (
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/muhurta"
)

func TestTarabalamTable(t *testing.T) {
	// Same nak → Janma (1)
	r, err := muhurta.Tarabalam(5, 5)
	if err != nil || r.Name != "Janma" || r.Auspicious {
		t.Fatalf("%+v %v", r, err)
	}
	// +1 → Sampat
	r, err = muhurta.Tarabalam(5, 6)
	if err != nil || r.Name != "Sampat" || !r.Auspicious {
		t.Fatalf("%+v %v", r, err)
	}
	// +2 → Vipat (inauspicious)
	r, err = muhurta.Tarabalam(1, 3)
	if err != nil || r.Name != "Vipat" || r.Auspicious {
		t.Fatalf("%+v %v", r, err)
	}
	// wrap: janma 27, transit 1 → Sampat
	r, err = muhurta.Tarabalam(27, 1)
	if err != nil || r.Name != "Sampat" {
		t.Fatalf("%+v %v", r, err)
	}
	if _, err := muhurta.Tarabalam(0, 1); err == nil {
		t.Fatal("expected range error")
	}
}

func TestChandrabalam(t *testing.T) {
	r, err := muhurta.Chandrabalam(1, 1) // same → auspicious
	if err != nil || !r.Auspicious {
		t.Fatalf("%+v %v", r, err)
	}
	r, err = muhurta.Chandrabalam(1, 2) // 2nd → weak
	if err != nil || r.Auspicious {
		t.Fatalf("%+v %v", r, err)
	}
	r, err = muhurta.Chandrabalam(1, 3) // 3rd → strong
	if err != nil || !r.Auspicious {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestPanchakaRahitaWeekdays(t *testing.T) {
	sr := time.Date(2026, 8, 20, 6, 0, 0, 0, time.UTC)
	ss := sr.Add(12 * time.Hour)
	for wd := time.Sunday; wd <= time.Saturday; wd++ {
		wins := muhurta.PanchakaRahita(sr, ss, wd)
		if len(wins) != 3 {
			t.Fatalf("%v len=%d", wd, len(wins))
		}
		for _, w := range wins {
			if !w.End.After(w.Start) || w.Start.Before(sr) || w.End.After(ss) {
				t.Fatalf("%v bad window %+v", wd, w)
			}
		}
	}
}

func TestPanchakaRahitaThursdaySlots(t *testing.T) {
	sr := time.Date(2026, 8, 20, 6, 0, 0, 0, time.UTC)
	ss := sr.Add(8 * time.Hour) // 8 parts of 1h
	wins := muhurta.PanchakaRahita(sr, ss, time.Thursday)
	// Thursday indices 0,3,5
	wantStarts := []time.Time{sr, sr.Add(3 * time.Hour), sr.Add(5 * time.Hour)}
	if len(wins) != 3 {
		t.Fatalf("%d", len(wins))
	}
	for i := range wantStarts {
		if !wins[i].Start.Equal(wantStarts[i]) {
			t.Fatalf("i=%d got %v want %v", i, wins[i].Start, wantStarts[i])
		}
	}
}
