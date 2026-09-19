package vaishnava_test

import (
	"testing"

	"github.com/shrimlum/panchang/internal/vaishnava"
)

func TestObservesEkadashi(t *testing.T) {
	cases := []struct {
		name              string
		target            int
		prev, today, next int
		pv                bool
		want              bool
	}{
		{"sampurna", 11, 10, 11, 12, false, true},
		{"athirikta_first_skipped", 11, 10, 11, 11, false, false},
		{"athirikta_last", 11, 11, 11, 12, false, true},
		{"viddha_postpone", 11, 10, 12, 13, false, true},
		{"kshaya", 11, 9, 12, 13, false, true},
		{"paksha_vardhini_skip_eka", 11, 10, 11, 12, true, false},
		{"paksha_vardhini_maha_dwa", 11, 11, 12, 13, true, true},
		{"krishna_paksha_vardhini_skip", 26, 25, 26, 27, true, false},
		{"krishna_paksha_vardhini_maha", 26, 26, 27, 28, true, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := vaishnava.ObservesEkadashi(tc.target, tc.prev, tc.today, tc.next, tc.pv)
			if got != tc.want {
				t.Fatalf("got %v want %v", got, tc.want)
			}
		})
	}
}

func TestPakshaVardhini(t *testing.T) {
	if !vaishnava.PakshaVardhini(true, []int{11, 12, 13, 14, 15, 15, 16}) {
		t.Fatal("expected Shukla Paksha Vardhini when Purnima spans two sunrises")
	}
	if vaishnava.PakshaVardhini(true, []int{11, 12, 13, 14, 15, 16}) {
		t.Fatal("single Purnima sunrise is not Paksha Vardhini")
	}
	if !vaishnava.PakshaVardhini(false, []int{26, 27, 28, 29, 30, 30, 1}) {
		t.Fatal("expected Krishna Paksha Vardhini when Amavasya spans two sunrises")
	}
	if vaishnava.PakshaVardhini(false, []int{26, 27, 28, 29, 30, 1}) {
		t.Fatal("single Amavasya sunrise is not Paksha Vardhini")
	}
}
