package muhurta_test

import (
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/muhurta"
)

func TestRecommendWindowsAvoidsRahu(t *testing.T) {
	base := time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)
	day := &muhurta.DailyResult{
		Choghadiya: []muhurta.ChoghadiyaSlot{
			{Kind: muhurta.ChoghadiyaAmrit, Start: base, End: base.Add(2 * time.Hour), Auspicious: true, Daytime: true},
		},
		Core: []muhurta.Window{
			{Name: "Rahu Kalam", Start: base.Add(30 * time.Minute), End: base.Add(90 * time.Minute), Inauspicious: true},
			{Name: "Abhijit", Start: base.Add(10 * time.Minute), End: base.Add(40 * time.Minute), HighlyFavour: true},
		},
		Hora: []muhurta.HoraSlot{
			{Lord: "Venus", Start: base, End: base.Add(2 * time.Hour)},
		},
	}
	wins := muhurta.RecommendWindows(day, muhurta.DefaultDailyRule(), nil)
	if len(wins) == 0 {
		t.Fatal("expected windows after subtracting Rahu")
	}
	for _, w := range wins {
		if w.Start.Equal(base) && w.End.Equal(base.Add(2*time.Hour)) {
			t.Fatalf("Rahu not subtracted: %+v", w)
		}
		if w.Score < 10 {
			t.Fatalf("score=%d", w.Score)
		}
	}
}

func TestRecommendWindowsBoostAbhijit(t *testing.T) {
	base := time.Date(2026, 8, 20, 8, 0, 0, 0, time.UTC)
	day := &muhurta.DailyResult{
		Choghadiya: []muhurta.ChoghadiyaSlot{
			{Kind: muhurta.ChoghadiyaShubh, Start: base, End: base.Add(time.Hour), Auspicious: true},
		},
		Core: []muhurta.Window{
			{Name: "Abhijit", Start: base, End: base.Add(30 * time.Minute), HighlyFavour: true},
		},
	}
	wins := muhurta.RecommendWindows(day, muhurta.DefaultDailyRule(), nil)
	if len(wins) == 0 {
		t.Fatal("expected window")
	}
	foundBoost := false
	for _, w := range wins {
		for _, m := range w.MatchedRules {
			if m == "boost:Abhijit" {
				foundBoost = true
			}
		}
	}
	if !foundBoost {
		t.Fatalf("expected Abhijit boost, got %+v", wins)
	}
}

func TestRecommendWindowsRequireAuspiciousTara(t *testing.T) {
	base := time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)
	day := &muhurta.DailyResult{
		Choghadiya: []muhurta.ChoghadiyaSlot{
			{Kind: muhurta.ChoghadiyaShubh, Start: base, End: base.Add(time.Hour), Auspicious: true},
		},
	}
	rule := muhurta.DefaultDailyRule()
	rule.RequireAuspTara = true
	bad := &muhurta.TaraResult{Name: "Vipat", Auspicious: false}
	if wins := muhurta.RecommendWindows(day, rule, bad); len(wins) != 0 {
		t.Fatalf("want empty got %+v", wins)
	}
	good := &muhurta.TaraResult{Name: "Sampat", Auspicious: true}
	if wins := muhurta.RecommendWindows(day, rule, good); len(wins) == 0 {
		t.Fatal("expected window with auspicious tara")
	}
}
