package electional_test

import (
	"testing"

	"github.com/shrimlum/panchang/internal/electional"
)

func TestInPitruPaksha(t *testing.T) {
	tests := []struct {
		name string
		snap electional.DaySnapshot
		want bool
	}{
		{
			name: "bhadrapada krishna pratipada",
			snap: electional.DaySnapshot{LunarMonth: 6, Paksha: "Krishna", Tithi: 16},
			want: true,
		},
		{
			name: "bhadrapada krishna amavasya",
			snap: electional.DaySnapshot{LunarMonth: 6, Paksha: "Krishna", Tithi: 30},
			want: true,
		},
		{
			name: "bhadrapada shukla",
			snap: electional.DaySnapshot{LunarMonth: 6, Paksha: "Shukla", Tithi: 5},
			want: false,
		},
		{
			name: "ashwin krishna not pitru",
			snap: electional.DaySnapshot{LunarMonth: 7, Paksha: "Krishna", Tithi: 20},
			want: false,
		},
		{
			name: "empty",
			snap: electional.DaySnapshot{},
			want: false,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := electional.InPitruPaksha(tc.snap); got != tc.want {
				t.Fatalf("InPitruPaksha() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestCheckGatesPitruPaksha(t *testing.T) {
	rule := electional.PurposeRule{ID: "marriage", ForbidPitruPaksha: true}
	snap := electional.DaySnapshot{LunarMonth: 6, Paksha: "Krishna", Tithi: 18}
	ok, reasons := electional.CheckGates(rule, snap, electional.AnchorContext{})
	if ok || len(reasons) == 0 || reasons[0] != "pitru_paksha forbidden" {
		t.Fatalf("ok=%v reasons=%v", ok, reasons)
	}
}
