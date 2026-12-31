package festival_test

import (
	"testing"

	"github.com/shrimlum/panchang/internal/festival"
)

func TestSmartaEkadashiUnmiliniKeepsFirstUdayaNotDashami(t *testing.T) {
	col := loadMiniVaishnavaCatalog(t)
	// Dashami at sunrise, Ekadashi at Madhyahna, next sunrise still Ekadashi.
	// Drik Unmilini lists the last Udaya (same civil day as ISKCON), not the Dashami morning.
	dashami := festival.DayContext{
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
	g0 := matchIDs(col.MatchDayContext(dashami))
	if g0["ekadashi-shukla"] {
		t.Fatalf("Unmilini Dashami morning must not be Smarta: %v", g0)
	}
	g1 := matchIDs(col.MatchDayContext(udaya))
	if !g1["ekadashi-shukla"] {
		t.Fatalf("Unmilini first Udaya missing Smarta: %v", g1)
	}
}

func TestSmartaEkadashiAlpaGaunaDashamiNotNextUdaya(t *testing.T) {
	col := loadMiniVaishnavaCatalog(t)
	// Next sunrise still Ekadashi, but it dies before sunrise+96m (2 muhurtas).
	// Drik Gauna/Trisparsha lists the Dashami morning (Yogini 2026-07-10).
	dashami := festival.DayContext{
		Sunrise:               festival.DayAngas{TithiNumber: 10, LunarMonth: 5},
		Madhyahna:             festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		NextSunrise:           festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		NextAfterSunrise:      festival.DayAngas{TithiNumber: 12, LunarMonth: 5},
		NextAfterSunriseShort: festival.DayAngas{TithiNumber: 12, LunarMonth: 5},
		Arunodaya:             festival.DayAngas{TithiNumber: 10, LunarMonth: 5},
	}
	udaya := festival.DayContext{
		Sunrise:           festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		AfterSunrise:      festival.DayAngas{TithiNumber: 12, LunarMonth: 5},
		AfterSunriseShort: festival.DayAngas{TithiNumber: 12, LunarMonth: 5},
		Madhyahna:         festival.DayAngas{TithiNumber: 12, LunarMonth: 5},
		PrevSunrise:       festival.DayAngas{TithiNumber: 10, LunarMonth: 5},
		PrevAfterSunrise:  festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		NextSunrise:       festival.DayAngas{TithiNumber: 12, LunarMonth: 5},
		Arunodaya:         festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		PrevArunodaya:     festival.DayAngas{TithiNumber: 10, LunarMonth: 5},
		NextArunodaya:     festival.DayAngas{TithiNumber: 12, LunarMonth: 5},
	}
	g0 := matchIDs(col.MatchDayContext(dashami))
	if !g0["ekadashi-shukla"] {
		t.Fatalf("alpa-Gauna Dashami morning must be Smarta: %v", g0)
	}
	g1 := matchIDs(col.MatchDayContext(udaya))
	if g1["ekadashi-shukla"] {
		t.Fatalf("alpa-Gauna next Udaya must not be Smarta: %v", g1)
	}
	if !g1["ekadashi-shukla-vaishnava"] {
		t.Fatalf("alpa-Gauna Udaya should still be Vaishnava: %v", g1)
	}
}

func TestSmartaEkadashiUnmiliniAlpaStillFirstUdaya(t *testing.T) {
	col := loadMiniVaishnavaCatalog(t)
	// Next sunrise Ekadashi still holds at sunrise+96m → Unmilini last Udaya.
	dashami := festival.DayContext{
		Sunrise:               festival.DayAngas{TithiNumber: 10, LunarMonth: 5},
		NextSunrise:           festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		NextAfterSunrise:      festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		NextAfterSunriseShort: festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		Madhyahna:             festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
	}
	udaya := festival.DayContext{
		Sunrise:           festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		AfterSunrise:      festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		AfterSunriseShort: festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		PrevSunrise:       festival.DayAngas{TithiNumber: 10, LunarMonth: 5},
		Madhyahna:         festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		NextSunrise:       festival.DayAngas{TithiNumber: 12, LunarMonth: 5},
	}
	if matchIDs(col.MatchDayContext(dashami))["ekadashi-shukla"] {
		t.Fatal("Unmilini with long leftover must not take Dashami morning")
	}
	if !matchIDs(col.MatchDayContext(udaya))["ekadashi-shukla"] {
		t.Fatal("Unmilini with long leftover must keep first Udaya")
	}
}

func TestSmartaEkadashiUnmiliniEarlyStartMediumLeftoverKeepsUdaya(t *testing.T) {
	col := loadMiniVaishnavaCatalog(t)
	// Padmini 2026-05-27: Ekadashi starts soon after Dashami sunrise, leftover ~84m.
	// Not Gauna — first Udaya, same civil day as ISKCON.
	dashami := festival.DayContext{
		Sunrise:               festival.DayAngas{TithiNumber: 10, LunarMonth: 5},
		AfterSunrise:          festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		AfterSunriseShort:     festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		NextSunrise:           festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		NextAfterSunrise:      festival.DayAngas{TithiNumber: 12, LunarMonth: 5},
		NextAfterSunriseShort: festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		Madhyahna:             festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
	}
	udaya := festival.DayContext{
		Sunrise:           festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		AfterSunrise:      festival.DayAngas{TithiNumber: 12, LunarMonth: 5},
		AfterSunriseShort: festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		PrevSunrise:       festival.DayAngas{TithiNumber: 10, LunarMonth: 5},
		PrevAfterSunrise:  festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		Madhyahna:         festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		NextSunrise:       festival.DayAngas{TithiNumber: 12, LunarMonth: 5},
	}
	if matchIDs(col.MatchDayContext(dashami))["ekadashi-shukla"] {
		t.Fatal("early-start Unmilini must not take Dashami morning")
	}
	if !matchIDs(col.MatchDayContext(udaya))["ekadashi-shukla"] {
		t.Fatal("early-start Unmilini must keep first Udaya")
	}
}
