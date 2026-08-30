package electional_test

import (
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/electional"
)

func marriageRule() electional.PurposeRule {
	return electional.PurposeRule{
		ID:                 "marriage",
		ForbidLunarMonths:  []int{4, 10, 11},
		ForbidTithis:       []int{4, 9, 14, 19, 24, 29, 30},
		ForbidAdhika:       true,
		ForbidPanchak:      true,
		AllowedLifeDays:    nil,
	}
}

func namkaranRule() electional.PurposeRule {
	return electional.PurposeRule{
		ID:              "namkaran",
		RequiredAnchor:  "birth_date",
		AllowedLifeDays: []int{11, 12},
	}
}

func goodMarriageSnap() electional.DaySnapshot {
	return electional.DaySnapshot{
		LunarMonth: 8,
		Tithi:      5,
		Adhika:     false,
		Panchak:    false,
	}
}

func TestCheckGatesNoRulesAlwaysEligible(t *testing.T) {
	rule := electional.PurposeRule{ID: "generic"}
	ok, reasons := electional.CheckGates(rule, goodMarriageSnap(), electional.AnchorContext{})
	if !ok || len(reasons) != 0 {
		t.Fatalf("ok=%v reasons=%v", ok, reasons)
	}
}

func TestMarriageRejectsForbiddenMonths(t *testing.T) {
	rule := marriageRule()
	for _, month := range []int{4, 10, 11} {
		snap := goodMarriageSnap()
		snap.LunarMonth = month
		ok, reasons := electional.CheckGates(rule, snap, electional.AnchorContext{})
		if ok {
			t.Fatalf("month %d should be rejected", month)
		}
		if len(reasons) == 0 {
			t.Fatalf("month %d: want reasons", month)
		}
	}
}

func TestMarriageRejectsAdhikaPanchakTithi(t *testing.T) {
	rule := marriageRule()
	snap := goodMarriageSnap()
	snap.Adhika = true
	if ok, _ := electional.CheckGates(rule, snap, electional.AnchorContext{}); ok {
		t.Fatal("adhika should reject")
	}
	snap = goodMarriageSnap()
	snap.Panchak = true
	if ok, _ := electional.CheckGates(rule, snap, electional.AnchorContext{}); ok {
		t.Fatal("panchak should reject")
	}
	snap = goodMarriageSnap()
	snap.Tithi = 9
	if ok, _ := electional.CheckGates(rule, snap, electional.AnchorContext{}); ok {
		t.Fatal("navami should reject")
	}
}

func TestMarriageAcceptsGoodDay(t *testing.T) {
	rule := marriageRule()
	ok, reasons := electional.CheckGates(rule, goodMarriageSnap(), electional.AnchorContext{})
	if !ok || len(reasons) != 0 {
		t.Fatalf("ok=%v reasons=%v", ok, reasons)
	}
}

func TestNamkaranLifeDayGate(t *testing.T) {
	rule := namkaranRule()
	loc := time.FixedZone("KTM", 5*3600+45*60)
	birth := time.Date(2026, 8, 1, 0, 0, 0, 0, loc)

	for _, tc := range []struct {
		queryDay int
		wantOK   bool
	}{
		{10, false},
		{11, true},
		{12, true},
		{13, false},
	} {
		query := time.Date(2026, 8, tc.queryDay, 12, 0, 0, 0, loc)
		anchor := electional.AnchorContext{
			BirthDate: birth,
			QueryDate: query,
			Location:  loc,
		}
		ok, _ := electional.CheckGates(rule, goodMarriageSnap(), anchor)
		if ok != tc.wantOK {
			t.Fatalf("query day %d: ok=%v want %v", tc.queryDay, ok, tc.wantOK)
		}
	}
}

func TestCheckGatesChaturmas(t *testing.T) {
	rule := electional.PurposeRule{ID: "marriage", ForbidChaturmas: true}
	snap := goodMarriageSnap()
	snap.Chaturmas = true
	ok, reasons := electional.CheckGates(rule, snap, electional.AnchorContext{})
	if ok || len(reasons) == 0 {
		t.Fatalf("ok=%v reasons=%v", ok, reasons)
	}
}

func TestRuleNeedsGates(t *testing.T) {
	if electional.RuleNeedsGates(electional.PurposeRule{ID: "generic"}) {
		t.Fatal("generic rule should not need gates")
	}
	if !electional.RuleNeedsGates(marriageRule()) {
		t.Fatal("marriage should need gates")
	}
	if !electional.RuleNeedsGates(namkaranRule()) {
		t.Fatal("namkaran should need gates")
	}
}
