package electional_test

import (
	"testing"

	"github.com/shrimlum/panchang/internal/electional"
)

func TestAngularSeparationWrap(t *testing.T) {
	if d := electional.AngularSeparation(350, 10); d != 20 {
		t.Fatalf("wrap got %v want 20", d)
	}
}

func TestCombustVenusWithin10Deg(t *testing.T) {
	if !electional.IsCombust(100, 105, 10) {
		t.Fatal("105° from 100 should be combust at 10° orb")
	}
}

func TestCombustVenusFreeAt11Deg(t *testing.T) {
	if electional.IsCombust(100, 111, 10) {
		t.Fatal("111° from 100 should be free at 10° orb")
	}
}

func TestCombustJupiterWithin11Deg(t *testing.T) {
	if !electional.IsCombust(200, 208, 11) {
		t.Fatal("8° separation should be combust at 11° orb")
	}
}

func TestCheckGatesShukraCombust(t *testing.T) {
	rule := electional.PurposeRule{
		ID:                  "marriage",
		ForbidShukraCombust: true,
	}
	snap := electional.DaySnapshot{ShukraCombust: true}
	ok, reasons := electional.CheckGates(rule, snap, electional.AnchorContext{})
	if ok || len(reasons) == 0 {
		t.Fatalf("ok=%v reasons=%v", ok, reasons)
	}
}
