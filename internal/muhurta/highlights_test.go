package muhurta_test

import (
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/muhurta"
)

func TestBuildHighlightsAuspiciousCore(t *testing.T) {
	base := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	d := &muhurta.DailyResult{
		Core: []muhurta.Window{
			{Name: "Abhijit", Start: base, End: base.Add(30 * time.Minute), HighlyFavour: true},
			{Name: "Rahu Kalam", Start: base, End: base.Add(time.Hour), Inauspicious: true},
		},
	}
	hl := muhurta.BuildHighlights(d)
	if len(hl.Auspicious) != 1 || hl.Auspicious[0].Name != "Abhijit" {
		t.Fatalf("auspicious=%+v", hl.Auspicious)
	}
	if len(hl.Avoid) != 1 || hl.Avoid[0].Name != "Rahu Kalam" {
		t.Fatalf("avoid=%+v", hl.Avoid)
	}
}

func TestBuildHighlightsIncludesSandhya(t *testing.T) {
	base := time.Date(2026, 6, 1, 5, 0, 0, 0, time.UTC)
	d := &muhurta.DailyResult{
		Core: []muhurta.Window{
			{Name: "Pratah Sandhya", Start: base, End: base.Add(72 * time.Minute)},
			{Name: "Madhyahna Sandhya", Start: base.Add(6 * time.Hour), End: base.Add(7 * time.Hour)},
			{Name: "Sayahna Sandhya", Start: base.Add(12 * time.Hour), End: base.Add(13 * time.Hour)},
			{Name: "Ratri Sandhya", Start: base.Add(18 * time.Hour), End: base.Add(19 * time.Hour)},
			{Name: "Nishita", Start: base.Add(18*time.Hour + 30*time.Minute), End: base.Add(19*time.Hour + 30*time.Minute), HighlyFavour: true},
			{Name: "Gulika", Start: base.Add(2 * time.Hour), End: base.Add(3 * time.Hour), Inauspicious: true},
		},
	}
	hl := muhurta.BuildHighlights(d)
	names := map[string]bool{}
	for _, s := range hl.Auspicious {
		names[s.Name] = true
	}
	for _, n := range []string{"Pratah Sandhya", "Madhyahna Sandhya", "Sayahna Sandhya", "Ratri Sandhya", "Nishita"} {
		if !names[n] {
			t.Fatalf("expected %s in auspicious, got %+v", n, hl.Auspicious)
		}
	}
	if len(hl.Avoid) != 1 || hl.Avoid[0].Name != "Gulika" {
		t.Fatalf("avoid=%+v", hl.Avoid)
	}
}

func TestBuildHighlightsChoghadiyaGood(t *testing.T) {
	base := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	d := &muhurta.DailyResult{
		Choghadiya: []muhurta.ChoghadiyaSlot{
			{Kind: muhurta.ChoghadiyaAmrit, Start: base, End: base.Add(time.Hour)},
			{Kind: muhurta.ChoghadiyaKaal, Start: base, End: base.Add(time.Hour), KaalVela: true},
		},
	}
	hl := muhurta.BuildHighlights(d)
	if len(hl.ChoghadiyaGood) != 1 {
		t.Fatalf("choghadiya=%d", len(hl.ChoghadiyaGood))
	}
}

func TestBuildHighlightsGoodWindowsSubtractsRahu(t *testing.T) {
	base := time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)
	d := &muhurta.DailyResult{
		Timezone: "UTC",
		Choghadiya: []muhurta.ChoghadiyaSlot{
			{Kind: muhurta.ChoghadiyaAmrit, Start: base, End: base.Add(2 * time.Hour), Auspicious: true},
		},
		Core: []muhurta.Window{
			{Name: "Rahu Kalam", Start: base.Add(30 * time.Minute), End: base.Add(90 * time.Minute), Inauspicious: true},
		},
	}
	hl := muhurta.BuildHighlights(d)
	if len(hl.GoodWindows) == 0 {
		t.Fatal("expected good_windows")
	}
	for _, w := range hl.GoodWindows {
		if w.Start.Equal(base) && w.End.Equal(base.Add(2*time.Hour)) {
			t.Fatalf("Rahu not subtracted in good_windows: %+v", w)
		}
	}
}
