package electional_test

import (
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/electional"
)

func TestApplyDayBoostsTithiAndWeekday(t *testing.T) {
	base := time.Date(2026, 8, 20, 10, 0, 0, 0, time.UTC)
	wins := []electional.ScoredWindow{
		{Start: base, End: base.Add(time.Hour), Score: 20},
	}
	snap := electional.DaySnapshot{
		Tithi:   5,
		Weekday: time.Wednesday,
	}
	rule := electional.PurposeRule{
		BoostTithis:   []int{5},
		BoostWeekdays: []int{3},
	}
	out := electional.ApplyDayBoosts(wins, snap, rule)
	if len(out) != 1 {
		t.Fatalf("len=%d", len(out))
	}
	if out[0].Score != 28 {
		t.Fatalf("score=%d want 28", out[0].Score)
	}
	foundTithi, foundWD := false, false
	for _, m := range out[0].MatchedRules {
		switch m {
		case "boost:tithi:5":
			foundTithi = true
		case "boost:weekday:Wed":
			foundWD = true
		}
	}
	if !foundTithi || !foundWD {
		t.Fatalf("rules=%v", out[0].MatchedRules)
	}
}

func TestApplyDayBoostsNoOpWhenEmpty(t *testing.T) {
	wins := []electional.ScoredWindow{{Score: 10}}
	out := electional.ApplyDayBoosts(wins, electional.DaySnapshot{Tithi: 5}, electional.PurposeRule{})
	if out[0].Score != 10 {
		t.Fatalf("score=%d", out[0].Score)
	}
}

func TestRuleHasDayBoosts(t *testing.T) {
	if !electional.RuleHasDayBoosts(electional.PurposeRule{BoostTithis: []int{5}}) {
		t.Fatal("expected boosts")
	}
	if electional.RuleHasDayBoosts(electional.PurposeRule{}) {
		t.Fatal("expected no boosts")
	}
}

func TestCheckGatesRejectsAmavasyaTithi(t *testing.T) {
	rule := electional.PurposeRule{
		ID:           "application_submit",
		ForbidTithis: []int{14, 29, 30},
	}
	snap := electional.DaySnapshot{Tithi: 30}
	ok, reasons := electional.CheckGates(rule, snap, electional.AnchorContext{})
	if ok || len(reasons) == 0 {
		t.Fatalf("ok=%v reasons=%v", ok, reasons)
	}
}
