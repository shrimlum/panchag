package festival_test

import (
	"strings"
	"testing"

	"github.com/shrimlum/panchang/internal/festival"
)

func TestKrishnaJanmashtamiVaishnavaRejectsSaptami(t *testing.T) {
	col := loadCatalog(t)
	r, ok := col.Get("krishna-janmashtami-vaishnava")
	if !ok {
		t.Fatal("missing krishna-janmashtami-vaishnava")
	}
	if r.Timing.Kaala != "सूर्योदयः" {
		t.Fatalf("kaala=%q want सूर्योदयः", r.Timing.Kaala)
	}
	if !strings.EqualFold(r.Timing.Priority, "janmashtami_vaishnava") {
		t.Fatalf("priority=%q want janmashtami_vaishnava", r.Timing.Priority)
	}
	// Next day: Ashtami sunrise → Vaishnava; Nishita Navami (Ashtami already taken) → no Smarta.
	day := festival.DayContext{
		Sunrise:     festival.DayAngas{TithiNumber: 23, LunarMonth: 5},
		Nishita:     festival.DayAngas{TithiNumber: 24, NakshatraNumber: 5, LunarMonth: 5},
		PrevNishita: festival.DayAngas{TithiNumber: 23, NakshatraNumber: 4, LunarMonth: 5},
		NextNishita: festival.DayAngas{TithiNumber: 25, NakshatraNumber: 6, LunarMonth: 5},
	}
	ids := matchIDs(col.MatchDayContext(day))
	if !ids["krishna-janmashtami-vaishnava"] {
		t.Fatalf("Vaishnava Ashtami sunrise; got %v", ids)
	}
	if ids["krishna-janmashtami"] {
		t.Fatalf("Smarta should stay on prior Rohini Nishita night; got %v", ids)
	}
}

func TestKrishnaJanmashtamiVaishnavaUttaraOnVriddhi(t *testing.T) {
	col := loadCatalog(t)
	day1 := festival.DayContext{
		Sunrise:     festival.DayAngas{TithiNumber: 23, LunarMonth: 5},
		NextSunrise: festival.DayAngas{TithiNumber: 23, LunarMonth: 5},
	}
	day2 := festival.DayContext{
		Sunrise:     festival.DayAngas{TithiNumber: 23, LunarMonth: 5},
		PrevSunrise: festival.DayAngas{TithiNumber: 23, LunarMonth: 5},
		NextSunrise: festival.DayAngas{TithiNumber: 24, LunarMonth: 5},
	}
	if matchIDs(col.MatchDayContext(day1))["krishna-janmashtami-vaishnava"] {
		t.Fatal("first of two Ashtami sunrises should defer (uttara)")
	}
	if !matchIDs(col.MatchDayContext(day2))["krishna-janmashtami-vaishnava"] {
		t.Fatal("last Ashtami sunrise should observe Vaishnava")
	}
}
