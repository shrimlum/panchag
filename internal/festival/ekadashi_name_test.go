package festival_test

import (
	"testing"

	"github.com/shrimlum/panchang/internal/festival"
)

func TestTraditionalEkadashiNames(t *testing.T) {
	col := loadCatalog(t)

	cases := []struct {
		month  int
		tithi  int
		adhika bool
		want   string
	}{
		{1, 11, false, "Kamada Ekadashi"},
		{1, 26, false, "Papamochani Ekadashi"},
		{3, 11, false, "Nirjala Ekadashi"},
		{4, 11, false, "Devshayani Ekadashi"},
		{8, 11, false, "Devutthana Ekadashi"},
		{9, 11, false, "Mokshada Ekadashi"},
		{10, 11, false, "Putrada Ekadashi"},
		{10, 26, false, "Saphala Ekadashi"},
		{5, 11, true, "Padmini Ekadashi"},
		{5, 26, true, "Parama Ekadashi"},
	}
	for _, tc := range cases {
		m := col.MatchDay(festival.DayAngas{
			TithiNumber: tc.tithi,
			LunarMonth:  tc.month,
			Adhika:      tc.adhika,
		})
		found := ""
		for _, x := range m {
			if x.ID == "ekadashi-shukla" || x.ID == "ekadashi-krishna" {
				found = x.Name
				break
			}
		}
		if found != tc.want {
			t.Fatalf("month=%d tithi=%d adhika=%v name=%q want %q (matches=%+v)",
				tc.month, tc.tithi, tc.adhika, found, tc.want, m)
		}
	}

	// Without lunar month, keep generic catalog label.
	m := col.MatchDay(festival.DayAngas{TithiNumber: 11})
	for _, x := range m {
		if x.ID == "ekadashi-shukla" && x.Name != "Shukla Ekadashi" {
			t.Fatalf("unknown month name=%q", x.Name)
		}
	}
}
