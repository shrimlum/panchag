package festival_test

import (
	"testing"

	"github.com/shrimlum/panchang/internal/festival"
)

func TestMonthlyPurnimaAndAmavasyaNames(t *testing.T) {
	col := loadCatalog(t)

	cases := []struct {
		month  int
		tithi  int
		adhika bool
		id     string
		want   string
	}{
		{1, 15, false, "purnima", "Chaitra Purnima"},
		{3, 15, false, "purnima", "Jyeshtha Purnima"},
		{8, 15, false, "purnima", "Kartika Purnima"},
		{12, 15, false, "purnima", "Phalguna Purnima"},
		{1, 30, false, "amavasya", "Chaitra Amavasya"},
		{6, 30, false, "amavasya", "Bhadrapada Amavasya"},
		{11, 30, false, "amavasya", "Magha Amavasya"},
	}
	for _, tc := range cases {
		m := col.MatchDay(festival.DayAngas{
			TithiNumber: tc.tithi,
			LunarMonth:  tc.month,
			Adhika:      tc.adhika,
		})
		found := ""
		for _, x := range m {
			if x.ID == tc.id {
				found = x.Name
				break
			}
		}
		if found != tc.want {
			t.Fatalf("month=%d tithi=%d adhika=%v id=%s name=%q want %q",
				tc.month, tc.tithi, tc.adhika, tc.id, found, tc.want)
		}
	}

	plain := col.MatchDay(festival.DayAngas{TithiNumber: 15})
	for _, x := range plain {
		if x.ID == "purnima" && x.Name != "Purnima" {
			t.Fatalf("unknown month purnima name=%q", x.Name)
		}
	}
}
