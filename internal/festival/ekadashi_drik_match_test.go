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

func TestSmartaEkadashiKshayaTrisparshaOnDashami(t *testing.T) {
	col := loadMiniVaishnavaCatalog(t)
	// Sunrise Dashami, next sunrise Dwadashi — Ekadashi never at Udaya.
	dashami := festival.DayContext{
		Sunrise:     festival.DayAngas{TithiNumber: 10, LunarMonth: 5},
		Madhyahna:   festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		NextSunrise: festival.DayAngas{TithiNumber: 12, LunarMonth: 5},
		Arunodaya:   festival.DayAngas{TithiNumber: 10, LunarMonth: 5},
	}
	dwa := festival.DayContext{
		Sunrise:       festival.DayAngas{TithiNumber: 12, LunarMonth: 5},
		PrevSunrise:   festival.DayAngas{TithiNumber: 10, LunarMonth: 5},
		Arunodaya:     festival.DayAngas{TithiNumber: 12, LunarMonth: 5},
		PrevArunodaya: festival.DayAngas{TithiNumber: 10, LunarMonth: 5},
	}
	if !matchIDs(col.MatchDayContext(dashami))["ekadashi-shukla"] {
		t.Fatal("kshaya/Trisparsha Dashami missing Smarta")
	}
	if matchIDs(col.MatchDayContext(dwa))["ekadashi-shukla"] {
		t.Fatal("Dwadashi after kshaya must not be Smarta")
	}
}

func TestSmartaEkadashiVanjuliKeepsFirstUdaya(t *testing.T) {
	col := loadMiniVaishnavaCatalog(t)
	day1 := festival.DayContext{
		Sunrise:       festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		Madhyahna:     festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		Arunodaya:     festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		PrevSunrise:   festival.DayAngas{TithiNumber: 10, LunarMonth: 5},
		PrevMadhyahna: festival.DayAngas{TithiNumber: 10, LunarMonth: 5},
		PrevArunodaya: festival.DayAngas{TithiNumber: 10, LunarMonth: 5},
		NextSunrise:   festival.DayAngas{TithiNumber: 12, LunarMonth: 5},
		NextArunodaya: festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
	}
	day2 := festival.DayContext{
		Sunrise:       festival.DayAngas{TithiNumber: 12, LunarMonth: 5},
		Madhyahna:     festival.DayAngas{TithiNumber: 12, LunarMonth: 5},
		Arunodaya:     festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		PrevSunrise:   festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		PrevMadhyahna: festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		PrevArunodaya: festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		NextSunrise:   festival.DayAngas{TithiNumber: 12, LunarMonth: 5},
		NextArunodaya: festival.DayAngas{TithiNumber: 12, LunarMonth: 5},
	}
	a := matchIDs(col.MatchDayContext(day1))
	b := matchIDs(col.MatchDayContext(day2))
	if !a["ekadashi-shukla"] {
		t.Fatalf("Vanjuli first Udaya missing Smarta: %v", a)
	}
	if b["ekadashi-shukla"] {
		t.Fatalf("Vanjuli Dwadashi must not be Smarta: %v", b)
	}
}

func TestSmartaEkadashiPakshavardhiniKeepsUdaya(t *testing.T) {
	col := loadMiniVaishnavaCatalog(t)
	udaya := festival.DayContext{
		Sunrise:               festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		Madhyahna:             festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		Arunodaya:             festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		PrevSunrise:           festival.DayAngas{TithiNumber: 10, LunarMonth: 5},
		PrevArunodaya:         festival.DayAngas{TithiNumber: 10, LunarMonth: 5},
		NextSunrise:           festival.DayAngas{TithiNumber: 12, LunarMonth: 5},
		NextArunodaya:         festival.DayAngas{TithiNumber: 12, LunarMonth: 5},
		UpcomingSunriseTithis: []int{11, 12, 13, 14, 15, 15, 16},
	}
	dwa := festival.DayContext{
		Sunrise:               festival.DayAngas{TithiNumber: 12, LunarMonth: 5},
		Madhyahna:             festival.DayAngas{TithiNumber: 12, LunarMonth: 5},
		Arunodaya:             festival.DayAngas{TithiNumber: 12, LunarMonth: 5},
		PrevSunrise:           festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		PrevMadhyahna:         festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		PrevArunodaya:         festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		NextSunrise:           festival.DayAngas{TithiNumber: 13, LunarMonth: 5},
		UpcomingSunriseTithis: []int{12, 13, 14, 15, 15, 16},
	}
	u := matchIDs(col.MatchDayContext(udaya))
	d := matchIDs(col.MatchDayContext(dwa))
	if !u["ekadashi-shukla"] {
		t.Fatalf("Pakshavardhini Udaya missing Smarta: %v", u)
	}
	if u["ekadashi-shukla-vaishnava"] {
		t.Fatalf("Pakshavardhini must skip Shuddha Vaishnava: %v", u)
	}
	if d["ekadashi-shukla"] {
		t.Fatalf("Pakshavardhini Dwadashi must not be Smarta: %v", d)
	}
	if !d["ekadashi-shukla-vaishnava"] {
		t.Fatalf("Pakshavardhini Dwadashi missing Vaishnava: %v", d)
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
