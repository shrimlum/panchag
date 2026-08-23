package electional_test

import (
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/electional"
	"github.com/shrimlum/panchang/internal/muhurta"
)

func TestLoadPurposesCatalog(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	path := filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", "data", "electional", "purposes.tsv"))
	c, err := electional.LoadTSV(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Rules) < 25 {
		t.Fatalf("rules=%d", len(c.Rules))
	}
	r, ok := c.Get("buy_vehicle")
	if !ok || r.NameEN == "" {
		t.Fatalf("%+v", r)
	}
}

func TestScoreDayAvoidsRahu(t *testing.T) {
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
	rule := electional.PurposeRule{
		ID: "buy_vehicle", PreferChoghadiya: []string{"Amrit"},
		ForbidCore: []string{"Rahu Kalam"}, BoostWindows: []string{"Abhijit"},
		PreferHoraLords: []string{"Venus"},
	}
	wins := electional.ScoreDay(day, rule, nil)
	if len(wins) == 0 {
		t.Fatal("expected windows after subtracting Rahu")
	}
	for _, w := range wins {
		if w.Start.Before(base.Add(90*time.Minute)) && w.End.After(base.Add(30*time.Minute)) {
			// segment must not overlap Rahu interior as a single uncut window
			if w.Start.Equal(base) && w.End.Equal(base.Add(2*time.Hour)) {
				t.Fatalf("Rahu not subtracted: %+v", w)
			}
		}
		if w.Score < 10 {
			t.Fatalf("score=%d", w.Score)
		}
	}
}

func TestScoreRequiresAuspiciousTara(t *testing.T) {
	base := time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)
	day := &muhurta.DailyResult{
		Choghadiya: []muhurta.ChoghadiyaSlot{
			{Kind: muhurta.ChoghadiyaShubh, Start: base, End: base.Add(time.Hour), Auspicious: true},
		},
	}
	rule := electional.PurposeRule{
		PreferChoghadiya: []string{"Shubh"}, RequireAuspTara: true,
	}
	bad := &muhurta.TaraResult{Name: "Vipat", Auspicious: false}
	if wins := electional.ScoreDay(day, rule, bad); len(wins) != 0 {
		t.Fatalf("want empty got %+v", wins)
	}
	good := &muhurta.TaraResult{Name: "Sampat", Auspicious: true}
	if wins := electional.ScoreDay(day, rule, good); len(wins) == 0 {
		t.Fatal("expected window with auspicious tara")
	}
}
