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
	prevSS := sr.Add(-10 * time.Hour)
	wins := muhurta.Core(sr, ss, time.Wednesday, prevSS, nsr)
	if len(wins) < 6 {
		t.Fatalf("len=%d", len(wins))
	}
	names := map[string]bool{}
	for _, w := range wins {
		names[w.Name] = true
		if !w.Interval.End.After(w.Interval.Start) {
			t.Fatalf("bad interval %+v", w)
		}
	}
	for _, n := range []string{
		"Rahu Kalam", "Yamaganda", "Gulika", "Brahma Muhurta", "Abhijit",
		"Vijaya Muhurta", "Nishita", "Pratah Sandhya", "Madhyahna Sandhya",
		"Sayahna Sandhya", "Ratri Sandhya", "Godhuli Muhurta",
	} {
		if !names[n] {
			t.Fatalf("missing %s", n)
		}
	}
}

func TestClassicalSandhyaWindows(t *testing.T) {
	// 12h day so Abhijit (48m) ≠ Madhyahna (±36m → 72m).
	sr := time.Date(2026, 6, 1, 6, 0, 0, 0, time.UTC)
	ss := time.Date(2026, 6, 1, 18, 0, 0, 0, time.UTC)
	nsr := time.Date(2026, 6, 2, 6, 0, 0, 0, time.UTC)
	wins := muhurta.Core(sr, ss, time.Monday, sr.Add(-12*time.Hour), nsr)
	byName := map[string]muhurta.Window{}
	for _, w := range wins {
		byName[w.Name] = w
	}
	want := map[string][2]time.Time{
		"Pratah Sandhya":    {sr.Add(-48 * time.Minute), sr.Add(24 * time.Minute)},
		"Madhyahna Sandhya": {sr.Add(12*time.Hour/2 - 36*time.Minute), sr.Add(12*time.Hour/2 + 36*time.Minute)},
		"Sayahna Sandhya":   {ss.Add(-24 * time.Minute), ss.Add(48 * time.Minute)},
		"Ratri Sandhya":     {ss.Add(12*time.Hour/2 - 36*time.Minute), ss.Add(12*time.Hour/2 + 36*time.Minute)},
	}
	for name, iv := range want {
		w, ok := byName[name]
		if !ok {
			t.Fatalf("missing %s", name)
		}
		if !w.Start.Equal(iv[0]) || !w.End.Equal(iv[1]) {
			t.Fatalf("%s got %v–%v want %v–%v", name, w.Start, w.End, iv[0], iv[1])
		}
	}
	abhijit, madhya := byName["Abhijit"], byName["Madhyahna Sandhya"]
	if abhijit.Start.Equal(madhya.Start) && abhijit.End.Equal(madhya.End) {
		t.Fatal("Abhijit must not equal Madhyahna Sandhya on a 12h day")
	}
	if abhijit.End.Sub(abhijit.Start) != 48*time.Minute {
		t.Fatalf("Abhijit len=%v want 48m", abhijit.End.Sub(abhijit.Start))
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

func TestBrahmaNightSlot(t *testing.T) {
	// Drik Chicago 2026-08-20 pin: Brahma ~4:42–5:23 AM with sunrise 6:04 AM.
	loc, _ := time.LoadLocation("America/Chicago")
	sr := time.Date(2026, 8, 20, 6, 4, 0, 0, loc)
	ss := time.Date(2026, 8, 20, 19, 43, 0, 0, loc)
	prevSS := time.Date(2026, 8, 19, 19, 41, 0, 0, loc)
	nsr := time.Date(2026, 8, 21, 6, 5, 0, 0, loc)
	wins := muhurta.Core(sr, ss, time.Thursday, prevSS, nsr)
	var brahma *muhurta.Window
	for i := range wins {
		if wins[i].Name == "Brahma Muhurta" {
			brahma = &wins[i]
			break
		}
	}
	if brahma == nil {
		t.Fatal("missing brahma")
	}
	startLocal := brahma.Start.In(loc).Format("15:04")
	endLocal := brahma.End.In(loc).Format("15:04")
	if startLocal != "04:42" && startLocal != "04:41" && startLocal != "04:40" {
		t.Errorf("brahma start %s want ~04:42", startLocal)
	}
	if endLocal != "05:23" && endLocal != "05:22" {
		t.Errorf("brahma end %s want ~05:23", endLocal)
	}
}
