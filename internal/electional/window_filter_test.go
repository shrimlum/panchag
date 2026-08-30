package electional_test

import (
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/electional"
)

func TestFilterWindowsMin5Min(t *testing.T) {
	base := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	rule := electional.PurposeRule{MinWindowMinutes: 5, UIMode: "year_calendar"}
	wins := []electional.ScoredWindow{
		{Start: base, End: base.Add(4 * time.Minute), Score: 20},
		{Start: base, End: base.Add(6 * time.Minute), Score: 10},
	}
	out := electional.FilterWindows(wins, rule, time.UTC)
	if len(out) != 1 || out[0].Score != 10 {
		t.Fatalf("filtered=%+v", out)
	}
}

func TestFilterWindowsMin48MinRitual(t *testing.T) {
	base := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	rule := electional.PurposeRule{ID: "hom_havan", MinWindowMinutes: 48, Category: "major"}
	wins := []electional.ScoredWindow{
		{Start: base, End: base.Add(30 * time.Minute), Score: 20},
		{Start: base, End: base.Add(50 * time.Minute), Score: 15},
	}
	out := electional.FilterWindows(wins, rule, time.UTC)
	if len(out) != 1 || out[0].Score != 15 {
		t.Fatalf("filtered=%+v", out)
	}
}

func TestFilterWindowsMaxStartHour21(t *testing.T) {
	loc := time.FixedZone("IST", 5*3600+30*60)
	base := time.Date(2026, 6, 1, 21, 30, 0, 0, loc)
	rule := electional.PurposeRule{MaxStartHour: 21}
	wins := []electional.ScoredWindow{
		{Start: base, End: base.Add(time.Hour), Score: 20},
		{Start: time.Date(2026, 6, 1, 10, 0, 0, 0, loc), End: time.Date(2026, 6, 1, 11, 0, 0, 0, loc), Score: 10},
	}
	out := electional.FilterWindows(wins, rule, loc)
	if len(out) != 1 || out[0].Score != 10 {
		t.Fatalf("filtered=%+v", out)
	}
}

func TestFilterWindowsForbidLagna(t *testing.T) {
	base := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	rule := electional.PurposeRule{ForbidLagnaSigns: []string{"Aries", "Scorpio"}}
	wins := []electional.ScoredWindow{
		{Start: base, End: base.Add(time.Hour), Score: 20, LagnaSign: "Aries"},
		{Start: base, End: base.Add(time.Hour), Score: 15, LagnaSign: "Taurus"},
	}
	out := electional.FilterWindows(wins, rule, time.UTC)
	if len(out) != 1 || out[0].LagnaSign != "Taurus" {
		t.Fatalf("filtered=%+v", out)
	}
}
