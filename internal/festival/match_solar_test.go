package festival_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shrimlum/panchang/internal/festival"
)

func TestSankrantiObservesOnAdhikaLunarDay(t *testing.T) {
	col := loadCatalog(t)
	// CHI 2029-style: Mesha ingress on an adhika lunar day must still observe.
	m := col.MatchDay(festival.DayAngas{
		SolarMonth: 1, SankrantiInto: 1, LunarMonth: 1, Adhika: true, TithiNumber: 30,
	})
	if !matchIDs(m)["mesha-sankranti"] {
		t.Fatalf("Mesha sankranti on adhika lunar day must observe; got %+v", m)
	}
	if matchIDs(m)["bishwakarma-puja"] {
		t.Fatalf("unexpected bishwakarma on Mesha day")
	}
}

func TestMatchSankrantiAnga(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "festivals.tsv")
	content := strings.Join([]string{
		"id\tname_en\tname_sa\ttags\tmonth_type\tmonth_number\tanga_type\tanga_number\tkaala\tpriority\tadhika_maasa_handling\tanchor_festival_id\toffset\tdescription_en",
		"makara-sankranti\tMaghe Sankranti\t\t\tsolar_sidereal_month\t10\tsankranti\t10\tसूर्योदयः\tpuurvaviddha\tnija_only\t\t0\t",
	}, "\n") + "\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	col, err := festival.LoadTSV(path)
	if err != nil {
		t.Fatal(err)
	}
	m := col.MatchDay(festival.DayAngas{SolarMonth: 10, SankrantiInto: 10})
	if len(m) != 1 || m[0].ID != "makara-sankranti" {
		t.Fatalf("got %+v", m)
	}
	m = col.MatchDay(festival.DayAngas{SolarMonth: 10, SankrantiInto: 0})
	if len(m) != 0 {
		t.Fatalf("non-sankranti day should not match: %+v", m)
	}
}

func TestMatchSolarSiderealMonth(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "festivals.tsv")
	content := strings.Join([]string{
		"id\tname_en\tname_sa\ttags\tmonth_type\tmonth_number\tanga_type\tanga_number\tkaala\tpriority\tadhika_maasa_handling\tanchor_festival_id\toffset\tdescription_en",
		"makara-sankranti\tMakar Sankranti\t\t\tsolar_sidereal_month\t10\tday\t1\tसूर्योदयः\tpuurvaviddha\tnija_only\t\t0\t",
	}, "\n") + "\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	col, err := festival.LoadTSV(path)
	if err != nil {
		t.Fatal(err)
	}
	// Sunday=0 → anga day 1; solar month 10 = Makara
	m := col.MatchDay(festival.DayAngas{SolarMonth: 10, WeekdayIndex: 0})
	if len(m) != 1 || m[0].ID != "makara-sankranti" {
		t.Fatalf("%+v", m)
	}
	m = col.MatchDay(festival.DayAngas{SolarMonth: 9, WeekdayIndex: 0})
	if len(m) != 0 {
		t.Fatalf("unexpected %+v", m)
	}
}

func TestBishwakarmaPujaOnKanyaSankranti(t *testing.T) {
	col := loadCatalog(t)
	m := col.MatchDay(festival.DayAngas{SolarMonth: 6, SankrantiInto: 6})
	ids := matchIDs(m)
	if !ids["bishwakarma-puja"] {
		t.Fatalf("Kanya sankranti day missing bishwakarma-puja: %+v", m)
	}
	if !ids["kanya-sankranti"] {
		t.Fatalf("Kanya sankranti day missing kanya-sankranti: %+v", m)
	}
	off := col.MatchDay(festival.DayAngas{SolarMonth: 6, SankrantiInto: 0})
	if matchIDs(off)["bishwakarma-puja"] {
		t.Fatalf("non-sankranti Kanya day must not match bishwakarma-puja: %+v", off)
	}
}

func TestSauneAndMaghSombar(t *testing.T) {
	col := loadCatalog(t)
	// Monday = WeekdayIndex 1 (anga_number 2)
	sauneMon := col.MatchDay(festival.DayAngas{SolarMonth: 4, WeekdayIndex: 1})
	if !matchIDs(sauneMon)["saune-sombar"] {
		t.Fatalf("Saun Monday missing saune-sombar: %+v", sauneMon)
	}
	sauneTue := col.MatchDay(festival.DayAngas{SolarMonth: 4, WeekdayIndex: 2})
	if matchIDs(sauneTue)["saune-sombar"] {
		t.Fatalf("Saun Tuesday must not match saune-sombar: %+v", sauneTue)
	}
	bhadraMon := col.MatchDay(festival.DayAngas{SolarMonth: 5, WeekdayIndex: 1})
	if matchIDs(bhadraMon)["saune-sombar"] {
		t.Fatalf("Bhadra Monday must not match saune-sombar: %+v", bhadraMon)
	}
	maghMon := col.MatchDay(festival.DayAngas{SolarMonth: 10, WeekdayIndex: 1})
	if !matchIDs(maghMon)["magh-sombar"] {
		t.Fatalf("Magh Monday missing magh-sombar: %+v", maghMon)
	}
	poushMon := col.MatchDay(festival.DayAngas{SolarMonth: 9, WeekdayIndex: 1})
	if matchIDs(poushMon)["magh-sombar"] {
		t.Fatalf("Poush Monday must not match magh-sombar: %+v", poushMon)
	}
}
