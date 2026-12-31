package electional_test

import (
	"testing"

	"github.com/shrimlum/panchang/internal/electional"
)

func TestCatalogMarriageV2Gates(t *testing.T) {
	cat, err := electional.LoadTSV(purposesPath(t))
	if err != nil {
		t.Fatal(err)
	}
	r, ok := cat.Get("marriage")
	if !ok {
		t.Fatal("marriage missing")
	}
	if !r.ForbidPitruPaksha || !r.ForbidEclipseSutak {
		t.Fatalf("pitru=%v eclipse=%v", r.ForbidPitruPaksha, r.ForbidEclipseSutak)
	}
	if len(r.ForbidWeekdays) != 2 || r.ForbidYogaQuality != "inauspicious" {
		t.Fatalf("weekdays=%v yoga=%q", r.ForbidWeekdays, r.ForbidYogaQuality)
	}
	if len(r.ForbidCombustAtWindow) != 2 {
		t.Fatalf("combust=%v", r.ForbidCombustAtWindow)
	}
}

func TestCatalogBuyHomeTierC(t *testing.T) {
	cat, err := electional.LoadTSV(purposesPath(t))
	if err != nil {
		t.Fatal(err)
	}
	r, ok := cat.Get("buy_home")
	if !ok {
		t.Fatal("buy_home missing")
	}
	if !r.ForbidPitruPaksha || !r.ForbidPanchak {
		t.Fatalf("pitru=%v panchak=%v", r.ForbidPitruPaksha, r.ForbidPanchak)
	}
}
