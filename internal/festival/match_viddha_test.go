package festival_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shrimlum/panchang/internal/festival"
)

func TestMatchUttaraviddhaPradosh(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "festivals.tsv")
	content := strings.Join([]string{
		"id\tname_en\tname_sa\ttags\tmonth_type\tmonth_number\tanga_type\tanga_number\tkaala\tpriority\tadhika_maasa_handling\tanchor_festival_id\toffset\tdescription_en",
		"diwali\tDiwali\t\t\tlunar_month\t7\ttithi\t30\tप्रदोषः\tuttaraviddha\tnija_only\t\t0\t",
	}, "\n") + "\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	col, err := festival.LoadTSV(path)
	if err != nil {
		t.Fatal(err)
	}
	// First of two Pradosh Amavasya evenings → skipped (uttaraviddha).
	m := col.MatchDayContext(festival.DayContext{
		Sunrise:     festival.DayAngas{TithiNumber: 29, LunarMonth: 7},
		Pradosh:     festival.DayAngas{TithiNumber: 30, LunarMonth: 7},
		NextPradosh: festival.DayAngas{TithiNumber: 30, LunarMonth: 7},
	})
	if len(m) != 0 {
		t.Fatalf("expected skip first vriddhi day %+v", m)
	}
	// Second evening → observes.
	m = col.MatchDayContext(festival.DayContext{
		Sunrise:     festival.DayAngas{TithiNumber: 30, LunarMonth: 7},
		Pradosh:     festival.DayAngas{TithiNumber: 30, LunarMonth: 7},
		NextPradosh: festival.DayAngas{TithiNumber: 1, LunarMonth: 8},
	})
	if len(m) != 1 || m[0].ID != "diwali" {
		t.Fatalf("expected diwali on last pradosh day %+v", m)
	}
}

func TestMatchKshayaUsesNextLunarMonth(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "festivals.tsv")
	content := strings.Join([]string{
		"id\tname_en\tname_sa\ttags\tmonth_type\tmonth_number\tanga_type\tanga_number\tkaala\tpriority\tadhika_maasa_handling\tanchor_festival_id\toffset\tdescription_en",
		"ghatasthapana\tGhatasthapana\t\t\tlunar_month\t7\ttithi\t1\tसूर्योदयः\tpuurvaviddha\tnija_only\t\t0\t",
	}, "\n") + "\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	col, err := festival.LoadTSV(path)
	if err != nil {
		t.Fatal(err)
	}
	// Sunrise Amavasya still prior month; Pratipada kshaya → next sunrise Ashwin.
	m := col.MatchDayContext(festival.DayContext{
		Sunrise:     festival.DayAngas{TithiNumber: 30, LunarMonth: 6},
		NextSunrise: festival.DayAngas{TithiNumber: 2, LunarMonth: 7},
	})
	if len(m) != 1 || m[0].ID != "ghatasthapana" {
		t.Fatalf("expected ghatasthapana on kshaya day %+v", m)
	}
}

func TestAdhikaNijaOnly(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "festivals.tsv")
	content := strings.Join([]string{
		"id\tname_en\tname_sa\ttags\tmonth_type\tmonth_number\tanga_type\tanga_number\tkaala\tpriority\tadhika_maasa_handling\tanchor_festival_id\toffset\tdescription_en",
		"nija-fest\tNija\t\t\tlunar_month\t0\ttithi\t11\tसूर्योदयः\tpuurvaviddha\tnija_only\t\t0\t",
		"adhika-fest\tAdhika\t\t\tlunar_month\t0\ttithi\t11\tसूर्योदयः\tpuurvaviddha\tadhika_only\t\t0\t",
	}, "\n") + "\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	col, err := festival.LoadTSV(path)
	if err != nil {
		t.Fatal(err)
	}
	nijaDay := festival.DayAngas{TithiNumber: 11, LunarMonth: 5, Adhika: false}
	adhikaDay := festival.DayAngas{TithiNumber: 11, LunarMonth: 5, Adhika: true}
	nijaHits := map[string]bool{}
	for _, m := range col.MatchDay(nijaDay) {
		nijaHits[m.ID] = true
	}
	if !nijaHits["nija-fest"] || nijaHits["adhika-fest"] {
		t.Fatalf("nija day hits=%v", nijaHits)
	}
	adhikaHits := map[string]bool{}
	for _, m := range col.MatchDay(adhikaDay) {
		adhikaHits[m.ID] = true
	}
	if adhikaHits["nija-fest"] || !adhikaHits["adhika-fest"] {
		t.Fatalf("adhika day hits=%v", adhikaHits)
	}
}

func TestPuurvaviddhaVriddhiFirstDayOnly(t *testing.T) {
	col := festival.NewCollection()
	if err := col.Add(festival.Rule{
		ID:     "ashtami-fest",
		Names:  map[string][]string{"en": {"Ashtami"}},
		Timing: festival.Timing{AngaType: "tithi", AngaNumber: 23, Priority: "puurvaviddha", Kaala: "सूर्योदयः"},
	}); err != nil {
		t.Fatal(err)
	}
	first := festival.DayContext{Sunrise: festival.DayAngas{TithiNumber: 23}}
	second := festival.DayContext{
		Sunrise:     festival.DayAngas{TithiNumber: 23},
		PrevSunrise: festival.DayAngas{TithiNumber: 23},
	}
	if m := col.MatchDayContext(first); len(m) != 1 || m[0].ID != "ashtami-fest" {
		t.Fatalf("first vriddhi day: %+v", m)
	}
	if m := col.MatchDayContext(second); len(m) != 0 {
		t.Fatalf("second vriddhi day should skip: %+v", m)
	}
	cal := col.MatchCalendar([]festival.DayContext{
		{Sunrise: festival.DayAngas{TithiNumber: 23}},
		{Sunrise: festival.DayAngas{TithiNumber: 23}, PrevSunrise: festival.DayAngas{TithiNumber: 23}},
	})
	if len(cal[0]) != 1 || len(cal[1]) != 0 {
		t.Fatalf("MatchCalendar vriddhi got day0=%+v day1=%+v", cal[0], cal[1])
	}
	// Explicit PrevSunrise still applies even when tithis match (non-static path via explicit prev).
	// Auto-fill is skipped for all-identical calendars (fake eph); use mixed tithis:
	mixed := col.MatchCalendar([]festival.DayContext{
		{Sunrise: festival.DayAngas{TithiNumber: 22}},
		{Sunrise: festival.DayAngas{TithiNumber: 23}},
		{Sunrise: festival.DayAngas{TithiNumber: 23}},
	})
	if len(mixed[1]) != 1 || len(mixed[2]) != 0 {
		t.Fatalf("auto vriddhi mixed got %+v %+v %+v", mixed[0], mixed[1], mixed[2])
	}
}
