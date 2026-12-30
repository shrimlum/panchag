package festival_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shrimlum/panchang/internal/festival"
)

func loadCatalog(t *testing.T) *festival.Collection {
	t.Helper()
	col, err := festival.Load(festival.DefaultRulesPath(rulesDir(t)))
	if err != nil {
		t.Fatal(err)
	}
	return col
}

func TestMatchAllCatalogTithis(t *testing.T) {
	col := loadCatalog(t)
	wantByTithi := map[int]string{
		11: "ekadashi-shukla",
		13: "pradosha-shukla",
		15: "purnima",
		19: "sankashti-chaturthi",
		26: "ekadashi-krishna",
		28: "pradosha-krishna",
		30: "amavasya",
	}
	monthly := 0
	for _, r := range col.Rules {
		if r.Timing.MonthNumber == 0 && r.Timing.AngaType == "tithi" && r.Timing.AnchorFestivalID == "" {
			monthly++
		}
	}
	if monthly < len(wantByTithi) {
		t.Fatalf("monthly tithi rules=%d want >=%d (catalog=%d)", monthly, len(wantByTithi), len(col.Rules))
	}
	for tithi, id := range wantByTithi {
		m := col.MatchDay(festival.DayAngas{TithiNumber: tithi})
		found := false
		for _, x := range m {
			if x.ID == id {
				found = true
				if x.Anga != "tithi" {
					t.Fatalf("tithi %d anga=%q", tithi, x.Anga)
				}
			}
		}
		if !found {
			t.Fatalf("tithi %d: got %+v want %s", tithi, m, id)
		}
	}
	// Non-festival bare tithi with no annual month still may match monthly only
	if m := col.MatchDay(festival.DayAngas{TithiNumber: 7}); len(m) != 0 {
		t.Fatalf("unexpected %+v", m)
	}
}

func TestNegativeRelativeOffset(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "festivals.tsv")
	content := strings.Join([]string{
		"id\tname_en\tname_sa\ttags\tmonth_type\tmonth_number\tanga_type\tanga_number\tkaala\tpriority\tadhika_maasa_handling\tanchor_festival_id\toffset\tdescription_en",
		"teej\tTeej\t\t\tlunar_month\t0\ttithi\t3\tसूर्योदयः\tpuurvaviddha\tnija_only\t\t0\t",
		"dar\tDar\t\t\t\t0\t\t0\t\t\t\tteej\t-1\t",
	}, "\n") + "\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	col, err := festival.LoadTSV(path)
	if err != nil {
		t.Fatal(err)
	}
	days := []festival.DayContext{
		{Sunrise: festival.DayAngas{TithiNumber: 2}},
		{Sunrise: festival.DayAngas{TithiNumber: 3}},
	}
	cal := col.MatchCalendar(days)
	if len(cal[1]) != 1 || cal[1][0].ID != "teej" {
		t.Fatalf("day1 %+v", cal[1])
	}
	if len(cal[0]) != 1 || cal[0][0].ID != "dar" || cal[0][0].Anga != "relative" {
		t.Fatalf("day0 (dar) %+v", cal[0])
	}
}

func TestUnknownKaalaFallsBackToSunrise(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "festivals.tsv")
	content := strings.Join([]string{
		"id\tname_en\tname_sa\ttags\tmonth_type\tmonth_number\tanga_type\tanga_number\tkaala\tpriority\tadhika_maasa_handling\tanchor_festival_id\toffset\tdescription_en",
		"odd-kaala\tOdd\t\t\tlunar_month\t0\ttithi\t11\tअपराह्णः\tpuurvaviddha\tnija_only\t\t0\t",
	}, "\n") + "\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	col, err := festival.LoadTSV(path)
	if err != nil {
		t.Fatal(err)
	}
	m := col.MatchDay(festival.DayAngas{TithiNumber: 11})
	if len(m) != 1 || m[0].ID != "odd-kaala" {
		t.Fatalf("expected sunrise fallback %+v", m)
	}
}

func TestMatchMonthScopedRule(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "festivals.tsv")
	content := strings.Join([]string{
		"id\tname_en\tname_sa\ttags\tmonth_type\tmonth_number\tanga_type\tanga_number\tkaala\tpriority\tadhika_maasa_handling\tanchor_festival_id\toffset\tdescription_en",
		"janmashtami\tKrishna Janmashtami\t\tAnnual\tlunar_month\t5\ttithi\t23\tसूर्योदयः\tpuurvaviddha\tnija_only\t\t0\t",
		"ashtami-any\tKrishna Ashtami\t\tMonthly\tlunar_month\t0\ttithi\t23\tसूर्योदयः\tpuurvaviddha\tnija_only\t\t0\t",
	}, "\n") + "\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	loaded, err := festival.LoadTSV(path)
	if err != nil {
		t.Fatal(err)
	}
	m := loaded.MatchDay(festival.DayAngas{TithiNumber: 23, LunarMonth: 5})
	if len(m) != 2 {
		t.Fatalf("month 5: %+v", m)
	}
	m = loaded.MatchDay(festival.DayAngas{TithiNumber: 23, LunarMonth: 1})
	if len(m) != 1 || m[0].ID != "ashtami-any" {
		t.Fatalf("month 1: %+v", m)
	}
	m = loaded.MatchDay(festival.DayAngas{TithiNumber: 23, LunarMonth: 0})
	if len(m) != 1 || m[0].ID != "ashtami-any" {
		t.Fatalf("unknown month: %+v", m)
	}
}

func TestMatchNakshatraAndSkipRelative(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "festivals.tsv")
	content := strings.Join([]string{
		"id\tname_en\tname_sa\ttags\tmonth_type\tmonth_number\tanga_type\tanga_number\tkaala\tpriority\tadhika_maasa_handling\tanchor_festival_id\toffset\tdescription_en",
		"rohini-day\tRohini\t\t\tlunar_month\t0\tnakshatra\t4\tसूर्योदयः\tpuurvaviddha\tnija_only\t\t0\t",
		"day-after\tDay After\t\t\t\t0\t\t0\t\t\t\trohini-day\t1\t",
	}, "\n") + "\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	col, err := festival.LoadTSV(path)
	if err != nil {
		t.Fatal(err)
	}
	m := col.MatchDay(festival.DayAngas{NakshatraNumber: 4})
	if len(m) != 1 || m[0].ID != "rohini-day" || m[0].Anga != "nakshatra" {
		t.Fatalf("%+v", m)
	}
	if _, ok := col.Get("day-after"); !ok {
		t.Fatal("relative rule should still load")
	}
	// Calendar relative pass
	days := []festival.DayContext{
		{Sunrise: festival.DayAngas{NakshatraNumber: 4}},
		{Sunrise: festival.DayAngas{NakshatraNumber: 5}},
	}
	cal := col.MatchCalendar(days)
	if len(cal[0]) != 1 || cal[0][0].ID != "rohini-day" {
		t.Fatalf("day0 %+v", cal[0])
	}
	if len(cal[1]) != 1 || cal[1][0].ID != "day-after" || cal[1][0].Anga != "relative" {
		t.Fatalf("day1 %+v", cal[1])
	}
}

func matchIDs(m []festival.Match) map[string]bool {
	out := map[string]bool{}
	for _, x := range m {
		out[x.ID] = true
	}
	return out
}
