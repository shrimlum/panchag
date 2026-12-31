package festival_test

import (
	"testing"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/festival"
)

func TestInNepal(t *testing.T) {
	cases := []struct {
		name string
		loc  domain.Location
		want bool
	}{
		{
			name: "kathmandu tz",
			loc:  domain.Location{Latitude: 27.72, Longitude: 85.32, Timezone: "Asia/Kathmandu"},
			want: true,
		},
		{
			name: "biratnagar bbox even if kolkata tz",
			loc:  domain.Location{Latitude: 26.45, Longitude: 87.27, Timezone: "Asia/Kolkata"},
			want: true,
		},
		{
			name: "delhi",
			loc:  domain.Location{Latitude: 28.61, Longitude: 77.21, Timezone: "Asia/Kolkata"},
			want: false,
		},
		{
			name: "mumbai",
			loc:  domain.Location{Latitude: 19.08, Longitude: 72.88, Timezone: "Asia/Kolkata"},
			want: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := festival.InNepal(tc.loc); got != tc.want {
				t.Fatalf("InNepal(%+v)=%v want %v", tc.loc, got, tc.want)
			}
		})
	}
}

func TestFilterNepalOnlyMatches(t *testing.T) {
	ms := []festival.Match{
		{ID: "holi-holika", Name: "Holika"},
		{ID: "holi-hills", Name: "Holi (Hills)", Tags: []string{"Annual", "Holi", "nepal_only"}},
		{ID: "holi-color", Name: "Holi (Color)", Tags: []string{"Annual", "Holi"}},
	}
	ktm := festival.FilterByLocation(ms, domain.Location{
		Latitude: 27.72, Longitude: 85.32, Timezone: "Asia/Kathmandu",
	})
	if len(ktm) != 3 {
		t.Fatalf("Nepal should keep hills+terai+holika, got %+v", ktm)
	}
	del := festival.FilterByLocation(ms, domain.Location{
		Latitude: 28.61, Longitude: 77.21, Timezone: "Asia/Kolkata",
	})
	ids := map[string]bool{}
	for _, m := range del {
		ids[m.ID] = true
	}
	if ids["holi-hills"] {
		t.Fatal("non-Nepal must drop holi-hills")
	}
	if !ids["holi-holika"] || !ids["holi-color"] {
		t.Fatalf("non-Nepal should keep holika+color, got %+v", del)
	}
}

func TestNepalHoliRelativeBothDays(t *testing.T) {
	col := &festival.Collection{Rules: []festival.Rule{
		{
			ID: "holi-holika", Names: map[string][]string{"en": {"Holika"}},
			Timing: festival.Timing{AngaType: "tithi", AngaNumber: 15, Priority: "holika_drik"},
		},
		{
			ID: "holi-hills", Names: map[string][]string{"en": {"Holi (Hills)"}},
			Tags:   []string{"Annual", "Holi", "nepal_only"},
			Timing: festival.Timing{AnchorFestivalID: "holi-holika", Offset: 0},
		},
		{
			ID: "holi-color", Names: map[string][]string{"en": {"Holi (Color)"}},
			Tags:   []string{"Annual", "Holi"},
			Timing: festival.Timing{AnchorFestivalID: "holi-holika", Offset: 1},
		},
	}}
	days := []festival.DayContext{
		{HolikaObserves: true},
		{},
	}
	cal := col.MatchCalendar(days)
	if !matchIDs(cal[0])["holi-holika"] || !matchIDs(cal[0])["holi-hills"] {
		t.Fatalf("Holika day want holika+hills, got %+v", cal[0])
	}
	if !matchIDs(cal[1])["holi-color"] {
		t.Fatalf("next day want color/terai, got %+v", cal[1])
	}
}
