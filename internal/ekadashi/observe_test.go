package ekadashi

import (
	"testing"
	"time"
)

func TestObservesSmarta(t *testing.T) {
	cases := []struct {
		name string
		in   ObserveIn
		want bool
	}{
		{"shuddha_udaya", ObserveIn{Sunrise: 11, NextSunrise: 12, PrevSunrise: 10, Alpa: 11}, true},
		{"unmilini_dashami_morning_skipped", ObserveIn{Sunrise: 10, NextSunrise: 11, PrevSunrise: 9, Alpa: 10, NextAlpa: 11, NextShort: 11}, false},
		{"unmilini_first_udaya", ObserveIn{Sunrise: 11, NextSunrise: 11, PrevSunrise: 10, Alpa: 11, Short: 11}, true},
		{"unmilini_early_start_medium_leftover", ObserveIn{Sunrise: 10, NextSunrise: 11, PrevSunrise: 9, Alpa: 11, NextAlpa: 12, NextShort: 11}, false},
		{"unmilini_early_start_udaya", ObserveIn{Sunrise: 11, NextSunrise: 12, PrevSunrise: 10, Alpa: 12, Short: 11, PrevAlpa: 11}, true},
		{"kshaya_trisparsha_dashami", ObserveIn{Sunrise: 10, NextSunrise: 12, PrevSunrise: 9}, true},
		{"alpa_very_short_leftover", ObserveIn{Sunrise: 10, NextSunrise: 11, PrevSunrise: 9, Alpa: 11, NextAlpa: 12, NextShort: 12}, true},
		{"alpa_very_short_next_udaya_skipped", ObserveIn{Sunrise: 11, NextSunrise: 12, PrevSunrise: 10, Alpa: 12, Short: 12, PrevAlpa: 11}, false},
		{"alpa_late_start_medium_leftover", ObserveIn{Sunrise: 10, NextSunrise: 11, PrevSunrise: 9, Alpa: 10, NextAlpa: 12, NextShort: 11}, true},
		{"alpa_late_start_next_udaya_skipped", ObserveIn{Sunrise: 11, NextSunrise: 12, PrevSunrise: 10, Alpa: 12, Short: 11, PrevAlpa: 10}, false},
		{"vriddhi_second_sunrise", ObserveIn{Sunrise: 11, NextSunrise: 12, PrevSunrise: 11, Alpa: 11}, false},
		{"krishna_kshaya", ObserveIn{Sunrise: 25, NextSunrise: 27, PrevSunrise: 24}, true},
		{"krishna_shuddha", ObserveIn{Sunrise: 26, NextSunrise: 27, PrevSunrise: 25, Alpa: 26}, true},
		{"unknown_prev_udaya", ObserveIn{Sunrise: 11, NextSunrise: 12}, true},
		{"unknown_alpa_not_gauna", ObserveIn{Sunrise: 10, NextSunrise: 11, PrevSunrise: 9}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ObservesSmarta(11, tc.in)
			if tc.in.Sunrise >= 25 || tc.in.NextSunrise >= 25 {
				got = ObservesSmarta(26, tc.in)
			}
			if got != tc.want {
				t.Fatalf("got %v want %v", got, tc.want)
			}
		})
	}
}

func TestAlpaWindows(t *testing.T) {
	if AlpaShortWindow != 48*time.Minute {
		t.Fatalf("AlpaShortWindow=%v want 48m", AlpaShortWindow)
	}
	if AlpaWindow != 96*time.Minute {
		t.Fatalf("AlpaWindow=%v want 96m", AlpaWindow)
	}
}
