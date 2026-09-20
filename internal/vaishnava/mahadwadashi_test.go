package vaishnava_test

import (
	"testing"

	"github.com/shrimlum/panchang/internal/vaishnava"
)

func TestClassifyMahadwadashi(t *testing.T) {
	cases := []struct {
		name string
		in   vaishnava.MahadwadashiInput
		want vaishnava.MahadwadashiType
	}{
		{
			name: "shuddha_none",
			in: vaishnava.MahadwadashiInput{
				Target: 11, Sunrise: 11, Madhyahna: 11, NextSunrise: 12,
				Arunodaya: 11, NextArunodaya: 12,
			},
			want: vaishnava.MahadwadashiNone,
		},
		{
			name: "pakshavardhini",
			in: vaishnava.MahadwadashiInput{
				Target: 11, Sunrise: 11, Madhyahna: 11, NextSunrise: 12,
				Arunodaya: 11, NextArunodaya: 12,
				UpcomingSunriseTithis: []int{11, 12, 13, 14, 15, 15, 16},
			},
			want: vaishnava.MahadwadashiPakshavardhini,
		},
		{
			name: "trisparsha_three_tithis",
			in: vaishnava.MahadwadashiInput{
				Target: 11, Sunrise: 10, Madhyahna: 11, NextSunrise: 12,
				Arunodaya: 10, NextArunodaya: 12,
			},
			want: vaishnava.MahadwadashiTrisparsha,
		},
		{
			name: "vanjuli_next_arunodaya_still_eka",
			in: vaishnava.MahadwadashiInput{
				Target: 11, Sunrise: 11, Madhyahna: 11, NextSunrise: 12,
				Arunodaya: 11, NextArunodaya: 11,
			},
			want: vaishnava.MahadwadashiVanjuli,
		},
		{
			name: "unmilini_starts_after_sunrise_vriddhi",
			in: vaishnava.MahadwadashiInput{
				Target: 11, Sunrise: 10, Madhyahna: 11, NextSunrise: 11,
				Arunodaya: 10, NextArunodaya: 11,
			},
			want: vaishnava.MahadwadashiUnmilini,
		},
		{
			name: "jayanti_rohini_on_dwadashi",
			in: vaishnava.MahadwadashiInput{
				Target: 11, Sunrise: 12, Madhyahna: 12, NextSunrise: 13,
				Arunodaya: 12, NextArunodaya: 13,
				SunriseNakshatra: 4,
			},
			want: vaishnava.MahadwadashiJayanti,
		},
		{
			name: "jayanti_punarvasu",
			in: vaishnava.MahadwadashiInput{
				Target: 26, Sunrise: 27, Madhyahna: 27, NextSunrise: 28,
				Arunodaya: 27, NextArunodaya: 28,
				SunriseNakshatra: 7,
			},
			want: vaishnava.MahadwadashiJayanti,
		},
		{
			name: "krishna_vanjuli",
			in: vaishnava.MahadwadashiInput{
				Target: 26, Sunrise: 26, Madhyahna: 26, NextSunrise: 27,
				Arunodaya: 26, NextArunodaya: 26,
			},
			want: vaishnava.MahadwadashiVanjuli,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := vaishnava.ClassifyMahadwadashi(tc.in)
			if got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
}

func TestClassifyMahadwadashiDoesNotChangeObservesEkadashi(t *testing.T) {
	// Vanjuli day-1: Arunodaya Athirikta first → Vaishnava still skips.
	in := vaishnava.MahadwadashiInput{
		Target: 11, Sunrise: 11, Madhyahna: 11, NextSunrise: 12,
		Arunodaya: 11, NextArunodaya: 11,
	}
	if vaishnava.ClassifyMahadwadashi(in) != vaishnava.MahadwadashiVanjuli {
		t.Fatal("expected vanjuli label")
	}
	if vaishnava.ObservesEkadashi(11, 10, 11, 11, false) {
		t.Fatal("ObservesEkadashi must still skip Athirikta first day")
	}
	if !vaishnava.ObservesEkadashi(11, 11, 11, 12, false) {
		t.Fatal("ObservesEkadashi must still take Athirikta last day")
	}
}
