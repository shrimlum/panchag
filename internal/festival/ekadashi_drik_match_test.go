package festival_test

import (
	"testing"

	"github.com/shrimlum/panchang/internal/festival"
)

// Drik Smarta begin-day (Dashami sunrise + Ekadashi by Madhyahna) is not wired:
// across KTM+CHI 2025–2027 the Madhyahna rule over-fires (~81%) and true/false
// begin cases share identical sunrise/mid/aparahna/arun samples. Smarta stays Udaya.
func TestSmartaEkadashiRejectsBeginDayKeepsUdaya(t *testing.T) {
	col := loadMiniVaishnavaCatalog(t)
	begin := festival.DayContext{
		Sunrise:     festival.DayAngas{TithiNumber: 10, LunarMonth: 5},
		Madhyahna:   festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		NextSunrise: festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		Arunodaya:   festival.DayAngas{TithiNumber: 10, LunarMonth: 5},
	}
	udaya := festival.DayContext{
		Sunrise:       festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		Madhyahna:     festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		PrevSunrise:   festival.DayAngas{TithiNumber: 10, LunarMonth: 5},
		PrevMadhyahna: festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		NextSunrise:   festival.DayAngas{TithiNumber: 12, LunarMonth: 5},
		Arunodaya:     festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		PrevArunodaya: festival.DayAngas{TithiNumber: 10, LunarMonth: 5},
		NextArunodaya: festival.DayAngas{TithiNumber: 12, LunarMonth: 5},
	}
	if matchIDs(col.MatchDayContext(begin))["ekadashi-shukla"] {
		t.Fatal("begin-day must not be Smarta until a reliable Drik discriminator exists")
	}
	g := matchIDs(col.MatchDayContext(udaya))
	if !g["ekadashi-shukla"] {
		t.Fatalf("Udaya must be Smarta: %v", g)
	}
	if !g["ekadashi-shukla-vaishnava"] {
		t.Fatalf("Udaya should also be Vaishnava when Arunodaya is Ekadashi: %v", g)
	}
}

func TestVaishnavaEkadashiAthiriktaLastDayOnly(t *testing.T) {
	col := loadMiniVaishnavaCatalog(t)
	day1 := festival.DayContext{
		Sunrise:       festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		Madhyahna:     festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		Arunodaya:     festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		PrevArunodaya: festival.DayAngas{TithiNumber: 10, LunarMonth: 5},
		NextArunodaya: festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		PrevSunrise:   festival.DayAngas{TithiNumber: 10, LunarMonth: 5},
		PrevMadhyahna: festival.DayAngas{TithiNumber: 10, LunarMonth: 5},
		NextSunrise:   festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
	}
	day2 := festival.DayContext{
		Sunrise:       festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		Madhyahna:     festival.DayAngas{TithiNumber: 12, LunarMonth: 5},
		Arunodaya:     festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		PrevArunodaya: festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		NextArunodaya: festival.DayAngas{TithiNumber: 12, LunarMonth: 5},
		PrevSunrise:   festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		PrevMadhyahna: festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		NextSunrise:   festival.DayAngas{TithiNumber: 12, LunarMonth: 5},
	}
	if matchIDs(col.MatchDayContext(day1))["ekadashi-shukla-vaishnava"] {
		t.Fatal("Athirikta first day must not be Vaishnava")
	}
	if !matchIDs(col.MatchDayContext(day2))["ekadashi-shukla-vaishnava"] {
		t.Fatal("Athirikta last day missing Vaishnava")
	}
}
