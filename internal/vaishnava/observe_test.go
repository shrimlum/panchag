package vaishnava_test

import (
	"testing"

	"github.com/shrimlum/panchang/internal/vaishnava"
)

func TestObservesEkadashi(t *testing.T) {
	cases := []struct {
		name       string
		target     int
		prev, today int
		want       bool
	}{
		{"invalid_target", 12, 11, 11, false},
		{"sampurna_shukla", 11, 10, 11, true},
		{"sampurna_krishna", 26, 25, 26, true},
		{"not_ekadashi_day", 11, 9, 10, false},
		{"viddha_postpone_shukla", 11, 10, 12, true},
		{"viddha_postpone_krishna", 26, 25, 27, true},
		{"viddha_ekadashi_day_skipped", 11, 9, 10, false}, // Dashami day is not the fast
		{"athirikta_first", 11, 10, 11, true},
		{"athirikta_second", 11, 11, 11, true},
		{"dwadashi_after_ekadashi_not_postpone", 11, 11, 12, false},
		{"kshaya_shukla_navami_to_dwadashi", 11, 9, 12, true},
		{"kshaya_krishna", 26, 24, 27, true},
		{"dwadashi_unrelated_prev", 11, 15, 12, false},
		{"zero_prev_dwadashi", 11, 0, 12, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := vaishnava.ObservesEkadashi(tc.target, tc.prev, tc.today)
			if got != tc.want {
				t.Fatalf("ObservesEkadashi(%d,%d,%d)=%v want %v",
					tc.target, tc.prev, tc.today, got, tc.want)
			}
		})
	}
}
