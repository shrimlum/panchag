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
