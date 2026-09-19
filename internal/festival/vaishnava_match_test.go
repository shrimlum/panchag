package festival_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shrimlum/panchang/internal/festival"
)

func TestVaishnavaEkadashiParallelSameDay(t *testing.T) {
	col := loadMiniVaishnavaCatalog(t)
	// Sunrise and Arunodaya both Ekadashi → both Smarta and Vaishnava.
	m := col.MatchDayContext(festival.DayContext{
		Sunrise:       festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		Arunodaya:     festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		PrevArunodaya: festival.DayAngas{TithiNumber: 10, LunarMonth: 5},
	})
	ids := matchIDs(m)
	if !ids["ekadashi-shukla"] || !ids["ekadashi-shukla-vaishnava"] {
		t.Fatalf("want both schools same day, got %v", ids)
	}
}

func TestVaishnavaEkadashiViddhaDiverges(t *testing.T) {
	col := loadMiniVaishnavaCatalog(t)
	// Day A: sunrise Ekadashi (Smarta), Arunodaya still Dashami → Vaishnava skips.
	dayA := festival.DayContext{
		Sunrise:       festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		Arunodaya:     festival.DayAngas{TithiNumber: 10, LunarMonth: 5},
		PrevArunodaya: festival.DayAngas{TithiNumber: 9, LunarMonth: 5},
	}
	// Day B: sunrise Dwadashi, Arunodaya Dwadashi after Dashami → Vaishnava observes.
	dayB := festival.DayContext{
		Sunrise:       festival.DayAngas{TithiNumber: 12, LunarMonth: 5},
		Arunodaya:     festival.DayAngas{TithiNumber: 12, LunarMonth: 5},
		PrevSunrise:   festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		PrevArunodaya: festival.DayAngas{TithiNumber: 10, LunarMonth: 5},
	}
	a := matchIDs(col.MatchDayContext(dayA))
	b := matchIDs(col.MatchDayContext(dayB))
	if !a["ekadashi-shukla"] {
		t.Fatalf("dayA missing Smarta: %v", a)
	}
	if a["ekadashi-shukla-vaishnava"] {
		t.Fatalf("dayA should not have Vaishnava (Viddha): %v", a)
	}
	if b["ekadashi-shukla"] {
		t.Fatalf("dayB should not have Smarta: %v", b)
	}
	if !b["ekadashi-shukla-vaishnava"] {
		t.Fatalf("dayB missing Vaishnava postpone: %v", b)
	}
}

func TestVaishnavaNamedMonthFilter(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "festivals.tsv")
	content := strings.Join([]string{
		"id\tname_en\tname_sa\ttags\tmonth_type\tmonth_number\tanga_type\tanga_number\tkaala\tpriority\tadhika_maasa_handling\tanchor_festival_id\toffset\tdescription_en",
		"devutthana-ekadashi\tDevutthana\t\t\tlunar_month\t8\ttithi\t11\tसूर्योदयः\tpuurvaviddha\tnija_only\t\t0\t",
		"devutthana-ekadashi-vaishnava\tDevutthana (Vaishnava)\t\tVaishnava\tlunar_month\t8\ttithi\t11\tअरुणोदयः\tvaishnava\tnija_only\t\t0\t",
	}, "\n") + "\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	col, err := festival.LoadTSV(path)
	if err != nil {
		t.Fatal(err)
	}
	wrongMonth := col.MatchDayContext(festival.DayContext{
		Sunrise:   festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
		Arunodaya: festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
	})
	if len(wrongMonth) != 0 {
		t.Fatalf("wrong month %+v", wrongMonth)
	}
	ok := col.MatchDayContext(festival.DayContext{
		Sunrise:   festival.DayAngas{TithiNumber: 11, LunarMonth: 8},
		Arunodaya: festival.DayAngas{TithiNumber: 11, LunarMonth: 8},
	})
	ids := matchIDs(ok)
	if !ids["devutthana-ekadashi"] || !ids["devutthana-ekadashi-vaishnava"] {
		t.Fatalf("want both named, got %v", ids)
	}
}

func TestVaishnavaEkadashiPakshaVardhiniMahadwadashi(t *testing.T) {
	col := loadMiniVaishnavaCatalog(t)
	// Same paksha: Ekadashi then Dwadashi, with Purnima spanning two sunrises later.
	days := []festival.DayContext{
		{Sunrise: festival.DayAngas{TithiNumber: 11, LunarMonth: 5}, Arunodaya: festival.DayAngas{TithiNumber: 11, LunarMonth: 5}},
		{Sunrise: festival.DayAngas{TithiNumber: 12, LunarMonth: 5}, Arunodaya: festival.DayAngas{TithiNumber: 12, LunarMonth: 5}},
		{Sunrise: festival.DayAngas{TithiNumber: 13, LunarMonth: 5}, Arunodaya: festival.DayAngas{TithiNumber: 13, LunarMonth: 5}},
		{Sunrise: festival.DayAngas{TithiNumber: 14, LunarMonth: 5}, Arunodaya: festival.DayAngas{TithiNumber: 14, LunarMonth: 5}},
		{Sunrise: festival.DayAngas{TithiNumber: 15, LunarMonth: 5}, Arunodaya: festival.DayAngas{TithiNumber: 15, LunarMonth: 5}},
		{Sunrise: festival.DayAngas{TithiNumber: 15, LunarMonth: 5}, Arunodaya: festival.DayAngas{TithiNumber: 15, LunarMonth: 5}},
		{Sunrise: festival.DayAngas{TithiNumber: 16, LunarMonth: 5}, Arunodaya: festival.DayAngas{TithiNumber: 16, LunarMonth: 5}},
	}
	cal := col.MatchCalendar(days)
	eka, dwa := matchIDs(cal[0]), matchIDs(cal[1])
	if eka["ekadashi-shukla-vaishnava"] {
		t.Fatalf("Paksha Vardhini must skip Shuddha Ekadashi: %v", eka)
	}
	if !eka["ekadashi-shukla"] {
		t.Fatalf("Smarta Udaya still on Ekadashi day: %v", eka)
	}
	if !dwa["ekadashi-shukla-vaishnava"] {
		t.Fatalf("Mahadwadashi day missing Vaishnava: %v", dwa)
	}
}

func TestVaishnavaMatchCalendarPrevArunodaya(t *testing.T) {
	col := loadMiniVaishnavaCatalog(t)
	days := []festival.DayContext{
		{
			Sunrise:   festival.DayAngas{TithiNumber: 11, LunarMonth: 5},
			Arunodaya: festival.DayAngas{TithiNumber: 10, LunarMonth: 5},
		},
		{
			Sunrise:   festival.DayAngas{TithiNumber: 12, LunarMonth: 5},
			Arunodaya: festival.DayAngas{TithiNumber: 12, LunarMonth: 5},
		},
	}
	cal := col.MatchCalendar(days)
	a, b := matchIDs(cal[0]), matchIDs(cal[1])
	if !a["ekadashi-shukla"] || a["ekadashi-shukla-vaishnava"] {
		t.Fatalf("day0 %v", a)
	}
	if b["ekadashi-shukla"] || !b["ekadashi-shukla-vaishnava"] {
		t.Fatalf("day1 %v", b)
	}
}

func TestSupportedForImportArunodayaVaishnava(t *testing.T) {
	ok := festival.Rule{
		ID: "v",
		Timing: festival.Timing{
			MonthType: "lunar_month", AngaType: "tithi", AngaNumber: 11,
			Kaala: "अरुणोदयः", Priority: "vaishnava",
		},
	}
	if !festival.SupportedForImport(ok) {
		t.Fatal("arunodaya+vaishnava should be supported")
	}
	noPri := ok
	noPri.Timing.Priority = "puurvaviddha"
	if festival.SupportedForImport(noPri) {
		t.Fatal("arunodaya without vaishnava priority unsupported")
	}
}

func loadMiniVaishnavaCatalog(t *testing.T) *festival.Collection {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "festivals.tsv")
	content := strings.Join([]string{
		"id\tname_en\tname_sa\ttags\tmonth_type\tmonth_number\tanga_type\tanga_number\tkaala\tpriority\tadhika_maasa_handling\tanchor_festival_id\toffset\tdescription_en",
		"ekadashi-shukla\tShukla Ekadashi\t\t\tlunar_month\t0\ttithi\t11\tसूर्योदयः\tpuurvaviddha\tnija_only\t\t0\t",
		"ekadashi-shukla-vaishnava\tShukla Ekadashi (Vaishnava)\t\tVaishnava\tlunar_month\t0\ttithi\t11\tअरुणोदयः\tvaishnava\tnija_only\t\t0\t",
	}, "\n") + "\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	col, err := festival.LoadTSV(path)
	if err != nil {
		t.Fatal(err)
	}
	return col
}
