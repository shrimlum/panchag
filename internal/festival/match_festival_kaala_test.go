package festival_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/shrimlum/panchang/internal/festival"
)

func TestMahaShivaratriNishitaChaturdashiUttaraviddha(t *testing.T) {
	col := loadCatalog(t)
	r, ok := col.Get("maha-shivaratri")
	if !ok {
		t.Fatal("missing maha-shivaratri")
	}
	if r.Timing.Kaala != "निशीथः" {
		t.Fatalf("kaala=%q want निशीथः", r.Timing.Kaala)
	}
	if r.Timing.AngaNumber != 29 || r.Timing.MonthNumber != 11 {
		t.Fatalf("want Magha Krishna Chaturdashi (11/29); month=%d anga=%d", r.Timing.MonthNumber, r.Timing.AngaNumber)
	}
	if !strings.EqualFold(r.Timing.Priority, "uttaraviddha") {
		t.Fatalf("priority=%q want uttaraviddha (last Nishita night when Chaturdashi spans two)", r.Timing.Priority)
	}
	// CHI 2028-style: Chaturdashi at Nishita on night1 and night2 → only night2.
	chatur := festival.DayAngas{TithiNumber: 29, LunarMonth: 11}
	trayo := festival.DayAngas{TithiNumber: 28, LunarMonth: 11}
	amavas := festival.DayAngas{TithiNumber: 30, LunarMonth: 11}
	night1 := col.MatchDayContext(festival.DayContext{
		Sunrise: trayo, Nishita: chatur, PrevNishita: trayo, NextNishita: chatur,
	})
	for _, x := range night1 {
		if x.ID == "maha-shivaratri" {
			t.Fatalf("first Nishita night must defer when next Nishita also has Chaturdashi; got %+v", night1)
		}
	}
	night2 := col.MatchDayContext(festival.DayContext{
		Sunrise: chatur, Nishita: chatur, PrevNishita: chatur, NextNishita: amavas,
	})
	found := false
	for _, x := range night2 {
		if x.ID == "maha-shivaratri" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("last Nishita night with Chaturdashi should observe; got %+v", night2)
	}
}

func TestAkshayaTritiyaUsesSunriseKaala(t *testing.T) {
	col := loadCatalog(t)
	r, ok := col.Get("akshaya-tritiya")
	if !ok {
		t.Fatal("missing akshaya-tritiya")
	}
	if r.Timing.Kaala != "मध्याह्नः" {
		t.Fatalf("akshaya kaala=%q want मध्याह्नः (Drik Tritiya-begin / midday)", r.Timing.Kaala)
	}
	if !slices.Contains(r.Timing.KaalaFallbacks, "सूर्योदयः") {
		t.Fatalf("akshaya fallbacks=%v want सूर्योदयः", r.Timing.KaalaFallbacks)
	}
	if r.Timing.MonthNumber != 2 || r.Timing.AngaNumber != 3 {
		t.Fatalf("want Vaishakha(2) Shukla Tritiya(3); month=%d anga=%d", r.Timing.MonthNumber, r.Timing.AngaNumber)
	}
	// Madhyahna Tritiya after Dwitiya sunrise (KTM 2026-style) → observe that day.
	m := col.MatchDayContext(festival.DayContext{
		Sunrise:   festival.DayAngas{TithiNumber: 2, LunarMonth: 2},
		Madhyahna: festival.DayAngas{TithiNumber: 3, LunarMonth: 2},
	})
	if !matchIDs(m)["akshaya-tritiya"] {
		t.Fatalf("Madhyahna Tritiya should match akshaya; got %+v", m)
	}
	// Dwitiya all day must not match.
	m = col.MatchDayContext(festival.DayContext{
		Sunrise:   festival.DayAngas{TithiNumber: 2, LunarMonth: 2},
		Madhyahna: festival.DayAngas{TithiNumber: 2, LunarMonth: 2},
	})
	if matchIDs(m)["akshaya-tritiya"] {
		t.Fatalf("Dwitiya Madhyahna must not match akshaya")
	}
}

// Tritiya only at next sunrise (misses Madhyahna day1) → Udaya fallback on day 2.
func TestAkshayaTritiyaSelectsNextSunriseWhenTritiyaStartsAfterSunrise(t *testing.T) {
	col := loadCatalog(t)
	day1 := festival.DayAngas{TithiNumber: 2, LunarMonth: 2}
	day2 := festival.DayAngas{TithiNumber: 3, LunarMonth: 2}
	m1 := col.MatchDayContext(festival.DayContext{
		Sunrise: day1, Madhyahna: day1, NextSunrise: day2,
		PrevSunrise: festival.DayAngas{TithiNumber: 1, LunarMonth: 2},
	})
	if matchIDs(m1)["akshaya-tritiya"] {
		t.Fatalf("day1 without Tritiya at Madhyahna/sunrise must not observe; got %+v", m1)
	}
	m2 := col.MatchDayContext(festival.DayContext{
		Sunrise: day2, Madhyahna: festival.DayAngas{TithiNumber: 4, LunarMonth: 2},
		PrevSunrise: day1, PrevMadhyahna: day1,
		NextSunrise: festival.DayAngas{TithiNumber: 4, LunarMonth: 2},
	})
	if !matchIDs(m2)["akshaya-tritiya"] {
		t.Fatalf("day2 sunrise Tritiya (Udaya fallback) should observe; got %+v", m2)
	}
}

func TestAkshayaTritiyaNoDoubleFireAfterMadhyahnaDay(t *testing.T) {
	col := loadCatalog(t)
	// Day1 Madhyahna Tritiya observed; day2 sunrise still Tritiya must not also fire.
	day1Sun := festival.DayAngas{TithiNumber: 2, LunarMonth: 2}
	day1Mid := festival.DayAngas{TithiNumber: 3, LunarMonth: 2}
	day2Sun := festival.DayAngas{TithiNumber: 3, LunarMonth: 2}
	day2Mid := festival.DayAngas{TithiNumber: 4, LunarMonth: 2}
	m1 := col.MatchDayContext(festival.DayContext{
		Sunrise: day1Sun, Madhyahna: day1Mid, NextSunrise: day2Sun, NextMadhyahna: day2Mid,
	})
	if !matchIDs(m1)["akshaya-tritiya"] {
		t.Fatalf("day1 Madhyahna Tritiya should observe; got %+v", m1)
	}
	m2 := col.MatchDayContext(festival.DayContext{
		Sunrise: day2Sun, Madhyahna: day2Mid, PrevSunrise: day1Sun, PrevMadhyahna: day1Mid,
	})
	if matchIDs(m2)["akshaya-tritiya"] {
		t.Fatalf("day2 must not double-fire after day1 Madhyahna; got %+v", m2)
	}
}

func TestRadhashtamiUsesMadhyahnaKaala(t *testing.T) {
	col := loadCatalog(t)
	r, ok := col.Get("radhashtami")
	if !ok {
		t.Fatal("missing radhashtami")
	}
	if r.Timing.Kaala != "मध्याह्नः" {
		t.Fatalf("radha kaala=%q want मध्याह्नः", r.Timing.Kaala)
	}
	if !slices.Contains(r.Timing.KaalaFallbacks, "अपराह्णः") || !slices.Contains(r.Timing.KaalaFallbacks, "सूर्योदयः") {
		t.Fatalf("radha fallbacks=%v want अपराह्णः|सूर्योदयः", r.Timing.KaalaFallbacks)
	}
	// CHI 2019-style: Saptami sunrise, Ashtami at Madhyahna → observe.
	m := col.MatchDayContext(festival.DayContext{
		Sunrise:   festival.DayAngas{TithiNumber: 7, LunarMonth: 6},
		Madhyahna: festival.DayAngas{TithiNumber: 8, LunarMonth: 6},
	})
	if !matchIDs(m)["radhashtami"] {
		t.Fatalf("Madhyahna Ashtami should match radhashtami; got %+v", m)
	}
	// KTM 2020-style: Madhyahna still Saptami, Aparahna Ashtami → observe.
	m = col.MatchDayContext(festival.DayContext{
		Sunrise:   festival.DayAngas{TithiNumber: 7, LunarMonth: 6},
		Madhyahna: festival.DayAngas{TithiNumber: 7, LunarMonth: 6},
		Aparahna:  festival.DayAngas{TithiNumber: 8, LunarMonth: 6},
	})
	if !matchIDs(m)["radhashtami"] {
		t.Fatalf("Aparahna Ashtami fallback should match radhashtami; got %+v", m)
	}
	m = col.MatchDayContext(festival.DayContext{
		Sunrise:   festival.DayAngas{TithiNumber: 7, LunarMonth: 6},
		Madhyahna: festival.DayAngas{TithiNumber: 7, LunarMonth: 6},
		Aparahna:  festival.DayAngas{TithiNumber: 7, LunarMonth: 6},
	})
	if matchIDs(m)["radhashtami"] {
		t.Fatalf("Saptami all daytime must not match radhashtami")
	}
}
