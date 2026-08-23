package electional_test

import (
	"testing"

	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/electional"
	"github.com/shrimlum/panchang/internal/muhurta"
	"github.com/shrimlum/panchang/internal/panchang"
)

func TestDaySnapshotFromPanchang(t *testing.T) {
	p := &panchang.DailyResult{
		Tithi:      anga.Tithi{Number: 5},
		Nakshatra:  anga.Nakshatra{Number: 12},
		LunarMonth: anga.LunarMonth{Number: 8, Adhika: false},
		DayFlags: []muhurta.DayFlag{
			{Name: "Panchak", Active: true},
			{Name: "Vinchudo", Active: false},
		},
	}
	snap := electional.DaySnapshotFromPanchang(p)
	if snap.Tithi != 5 || snap.Nakshatra != 12 || snap.LunarMonth != 8 {
		t.Fatalf("%+v", snap)
	}
	if !snap.Panchak || snap.Adhika {
		t.Fatalf("%+v", snap)
	}
}

func TestDaySnapshotFromPanchangNil(t *testing.T) {
	snap := electional.DaySnapshotFromPanchang(nil)
	if snap.Tithi != 0 || snap.Panchak {
		t.Fatalf("%+v", snap)
	}
}
