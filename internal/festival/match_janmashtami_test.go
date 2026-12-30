package festival_test

import (
	"strings"
	"testing"

	"github.com/shrimlum/panchang/internal/festival"
)

func TestKrishnaJanmashtamiSmartaNishitaRohini(t *testing.T) {
	col := loadCatalog(t)
	r, ok := col.Get("krishna-janmashtami")
	if !ok {
		t.Fatal("missing krishna-janmashtami")
	}
	if r.Timing.Kaala != "निशीथः" {
		t.Fatalf("kaala=%q want निशीथः (Smarta Nishita)", r.Timing.Kaala)
	}
	if !strings.EqualFold(r.Timing.Priority, "janmashtami_smarta") {
		t.Fatalf("priority=%q want janmashtami_smarta", r.Timing.Priority)
	}
	// CHI-style: Saptami sunrise, Ashtami+Rohini at Nishita → Smarta; not Vaishnava.
	night := festival.DayContext{
		Sunrise:     festival.DayAngas{TithiNumber: 22, LunarMonth: 5},
		Nishita:     festival.DayAngas{TithiNumber: 23, NakshatraNumber: 4, LunarMonth: 5},
		PrevNishita: festival.DayAngas{TithiNumber: 22, NakshatraNumber: 3, LunarMonth: 5},
		NextNishita: festival.DayAngas{TithiNumber: 24, NakshatraNumber: 5, LunarMonth: 5},
	}
	ids := matchIDs(col.MatchDayContext(night))
	if !ids["krishna-janmashtami"] {
		t.Fatalf("Smarta should observe Ashtami+Rohini Nishita on Saptami civil day; got %v", ids)
	}
	if ids["krishna-janmashtami-vaishnava"] {
		t.Fatalf("Vaishnava must reject Saptami sunrise; got %v", ids)
	}
}

func TestKrishnaJanmashtamiDrik2027UdayaJoin(t *testing.T) {
	col := loadCatalog(t)
	// Saptami sunrise, bare Ashtami Nishita, next sunrise Ashtami, next Nishita Rohini-only,
	// Jayanti on next Madhyahna → defer (Drik 2027 single date).
	night1 := festival.DayContext{
		Sunrise:       festival.DayAngas{TithiNumber: 22, LunarMonth: 5},
		Nishita:       festival.DayAngas{TithiNumber: 23, NakshatraNumber: 3, LunarMonth: 5},
		PrevNishita:   festival.DayAngas{TithiNumber: 22, NakshatraNumber: 2, LunarMonth: 5},
		NextNishita:   festival.DayAngas{TithiNumber: 24, NakshatraNumber: 4, LunarMonth: 5},
		NextSunrise:   festival.DayAngas{TithiNumber: 23, NakshatraNumber: 3, LunarMonth: 5},
		NextMadhyahna: festival.DayAngas{TithiNumber: 23, NakshatraNumber: 4, LunarMonth: 5},
	}
	if matchIDs(col.MatchDayContext(night1))["krishna-janmashtami"] {
		t.Fatal("bare Ashtami on Saptami sunrise must defer when Jayanti exists (Drik 2027)")
	}
	// Udaya Ashtami day after deferred bare Nishita → Smarta + Vaishnava same civil day.
	day2 := festival.DayContext{
		Sunrise:     festival.DayAngas{TithiNumber: 23, NakshatraNumber: 3, LunarMonth: 5},
		Madhyahna:   festival.DayAngas{TithiNumber: 23, NakshatraNumber: 4, LunarMonth: 5},
		Nishita:     festival.DayAngas{TithiNumber: 24, NakshatraNumber: 4, LunarMonth: 5},
		PrevSunrise: festival.DayAngas{TithiNumber: 22, LunarMonth: 5},
		PrevNishita: festival.DayAngas{TithiNumber: 23, NakshatraNumber: 3, LunarMonth: 5},
		NextNishita: festival.DayAngas{TithiNumber: 25, NakshatraNumber: 5, LunarMonth: 5},
		NextSunrise: festival.DayAngas{TithiNumber: 24, LunarMonth: 5},
	}
	ids := matchIDs(col.MatchDayContext(day2))
	if !ids["krishna-janmashtami"] {
		t.Fatal("Smarta Udaya-join should observe Ashtami sunrise day")
	}
	if !ids["krishna-janmashtami-vaishnava"] {
		t.Fatal("Vaishnava should observe Ashtami sunrise day")
	}
}

func TestKrishnaJanmashtamiKeepsBareWhenNoJayanti(t *testing.T) {
	col := loadCatalog(t)
	// CHI 2017-style: same Nishita shape as 2027 deferral, but Rohini never meets Ashtami.
	night1 := festival.DayContext{
		Sunrise:       festival.DayAngas{TithiNumber: 22, LunarMonth: 5},
		Nishita:       festival.DayAngas{TithiNumber: 23, NakshatraNumber: 3, LunarMonth: 5},
		PrevNishita:   festival.DayAngas{TithiNumber: 22, NakshatraNumber: 2, LunarMonth: 5},
		NextNishita:   festival.DayAngas{TithiNumber: 24, NakshatraNumber: 4, LunarMonth: 5},
		NextSunrise:   festival.DayAngas{TithiNumber: 23, NakshatraNumber: 3, LunarMonth: 5},
		NextMadhyahna: festival.DayAngas{TithiNumber: 23, NakshatraNumber: 3, LunarMonth: 5},
		NextAparahna:  festival.DayAngas{TithiNumber: 24, NakshatraNumber: 3, LunarMonth: 5},
	}
	if !matchIDs(col.MatchDayContext(night1))["krishna-janmashtami"] {
		t.Fatal("bare Ashtami without Jayanti must stay on Saptami civil day (Drik CHI 2017)")
	}
	day2 := festival.DayContext{
		Sunrise:     festival.DayAngas{TithiNumber: 23, NakshatraNumber: 3, LunarMonth: 5},
		Madhyahna:   festival.DayAngas{TithiNumber: 23, NakshatraNumber: 3, LunarMonth: 5},
		Nishita:     festival.DayAngas{TithiNumber: 24, NakshatraNumber: 4, LunarMonth: 5},
		PrevSunrise: festival.DayAngas{TithiNumber: 22, LunarMonth: 5},
		PrevNishita: festival.DayAngas{TithiNumber: 23, NakshatraNumber: 3, LunarMonth: 5},
		NextNishita: festival.DayAngas{TithiNumber: 25, NakshatraNumber: 5, LunarMonth: 5},
		NextSunrise: festival.DayAngas{TithiNumber: 24, LunarMonth: 5},
	}
	ids := matchIDs(col.MatchDayContext(day2))
	if ids["krishna-janmashtami"] {
		t.Fatal("must not Udaya-join Smarta when Jayanti never exists")
	}
	if !ids["krishna-janmashtami-vaishnava"] {
		t.Fatal("Vaishnava still observes Ashtami sunrise")
	}
}

func TestKrishnaJanmashtamiSmartaPrefersRohiniAmongAshtamiNights(t *testing.T) {
	col := loadCatalog(t)
	// Two Ashtami Nishita nights: night1 without Rohini → defer; night2 with Rohini → take.
	night1 := festival.DayContext{
		Sunrise:     festival.DayAngas{TithiNumber: 22, LunarMonth: 5},
		Nishita:     festival.DayAngas{TithiNumber: 23, NakshatraNumber: 3, LunarMonth: 5},
		PrevNishita: festival.DayAngas{TithiNumber: 22, NakshatraNumber: 2, LunarMonth: 5},
		NextNishita: festival.DayAngas{TithiNumber: 23, NakshatraNumber: 4, LunarMonth: 5},
	}
	night2 := festival.DayContext{
		Sunrise:     festival.DayAngas{TithiNumber: 23, LunarMonth: 5},
		Nishita:     festival.DayAngas{TithiNumber: 23, NakshatraNumber: 4, LunarMonth: 5},
		PrevNishita: festival.DayAngas{TithiNumber: 23, NakshatraNumber: 3, LunarMonth: 5},
		NextNishita: festival.DayAngas{TithiNumber: 24, NakshatraNumber: 5, LunarMonth: 5},
	}
	if matchIDs(col.MatchDayContext(night1))["krishna-janmashtami"] {
		t.Fatal("first Ashtami Nishita without Rohini should defer")
	}
	if !matchIDs(col.MatchDayContext(night2))["krishna-janmashtami"] {
		t.Fatal("Ashtami+Rohini Nishita should observe Smarta")
	}
}

func TestKrishnaJanmashtamiSmartaPuurvaBareAshtami(t *testing.T) {
	col := loadCatalog(t)
	night1 := festival.DayContext{
		Sunrise:     festival.DayAngas{TithiNumber: 22, LunarMonth: 5},
		Nishita:     festival.DayAngas{TithiNumber: 23, NakshatraNumber: 3, LunarMonth: 5},
		PrevNishita: festival.DayAngas{TithiNumber: 22, NakshatraNumber: 2, LunarMonth: 5},
		NextNishita: festival.DayAngas{TithiNumber: 23, NakshatraNumber: 3, LunarMonth: 5},
	}
	night2 := festival.DayContext{
		Sunrise:     festival.DayAngas{TithiNumber: 23, LunarMonth: 5},
		Nishita:     festival.DayAngas{TithiNumber: 23, NakshatraNumber: 3, LunarMonth: 5},
		PrevNishita: festival.DayAngas{TithiNumber: 23, NakshatraNumber: 3, LunarMonth: 5},
		NextNishita: festival.DayAngas{TithiNumber: 24, NakshatraNumber: 5, LunarMonth: 5},
	}
	if !matchIDs(col.MatchDayContext(night1))["krishna-janmashtami"] {
		t.Fatal("first bare Ashtami Nishita should observe")
	}
	if matchIDs(col.MatchDayContext(night2))["krishna-janmashtami"] {
		t.Fatal("second bare Ashtami Nishita should defer")
	}
}
