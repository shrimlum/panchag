package festival_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shrimlum/panchang/internal/festival"
)

func TestMatchNishitaKaala(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "festivals.tsv")
	content := strings.Join([]string{
		"id\tname_en\tname_sa\ttags\tmonth_type\tmonth_number\tanga_type\tanga_number\tkaala\tpriority\tadhika_maasa_handling\tanchor_festival_id\toffset\tdescription_en",
		"nishita-ashtami\tNishita Ashtami\t\t\tlunar_month\t0\ttithi\t23\tनिशीथः\tpuurvaviddha\tnija_only\t\t0\t",
	}, "\n") + "\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	col, err := festival.LoadTSV(path)
	if err != nil {
		t.Fatal(err)
	}
	// Sunrise Navami, Nishita Ashtami
	m := col.MatchDayContext(festival.DayContext{
		Sunrise: festival.DayAngas{TithiNumber: 24, LunarMonth: 6},
		Nishita: festival.DayAngas{TithiNumber: 23, LunarMonth: 6},
	})
	if len(m) != 1 || m[0].ID != "nishita-ashtami" {
		t.Fatalf("%+v", m)
	}
	m = col.MatchDayContext(festival.DayContext{
		Sunrise: festival.DayAngas{TithiNumber: 24, LunarMonth: 6},
		Nishita: festival.DayAngas{TithiNumber: 24, LunarMonth: 6},
	})
	if len(m) != 0 {
		t.Fatalf("unexpected %+v", m)
	}
}

func TestMatchPradoshMadhyahnaAparahnaKaala(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "festivals.tsv")
	content := strings.Join([]string{
		"id\tname_en\tname_sa\ttags\tmonth_type\tmonth_number\tanga_type\tanga_number\tkaala\tpriority\tadhika_maasa_handling\tanchor_festival_id\toffset\tdescription_en",
		"diwali-pradosh\tDiwali\t\t\tlunar_month\t0\ttithi\t30\tप्रदोषः\tpuurvaviddha\tnija_only\t\t0\t",
		"ganesh-madhyahna\tGanesh\t\t\tlunar_month\t0\ttithi\t4\tमध्याह्नः\tpuurvaviddha\tnija_only\t\t0\t",
		"dashami-aparahna\tVijaya\t\t\tlunar_month\t0\ttithi\t10\tअपराह्णः\tpuurvaviddha\tnija_only\t\t0\t",
	}, "\n") + "\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	col, err := festival.LoadTSV(path)
	if err != nil {
		t.Fatal(err)
	}
	// Sunrise Chaturdashi, Pradosh Amavasya → Diwali on this civil day.
	m := col.MatchDayContext(festival.DayContext{
		Sunrise:   festival.DayAngas{TithiNumber: 29, LunarMonth: 7},
		Pradosh:   festival.DayAngas{TithiNumber: 30, LunarMonth: 7},
		Madhyahna: festival.DayAngas{TithiNumber: 29, LunarMonth: 7},
		Aparahna:  festival.DayAngas{TithiNumber: 29, LunarMonth: 7},
	})
	if len(m) != 1 || m[0].ID != "diwali-pradosh" {
		t.Fatalf("pradosh %+v", m)
	}
	// Sunrise Tritiya, Madhyahna Chaturthi → Ganesh.
	m = col.MatchDayContext(festival.DayContext{
		Sunrise:   festival.DayAngas{TithiNumber: 3, LunarMonth: 6},
		Pradosh:   festival.DayAngas{TithiNumber: 4, LunarMonth: 6},
		Madhyahna: festival.DayAngas{TithiNumber: 4, LunarMonth: 6},
		Aparahna:  festival.DayAngas{TithiNumber: 4, LunarMonth: 6},
	})
	ids := map[string]bool{}
	for _, x := range m {
		ids[x.ID] = true
	}
	if !ids["ganesh-madhyahna"] {
		t.Fatalf("madhyahna %+v", m)
	}
	// Sunrise Navami, Aparahna Dashami → Vijaya.
	m = col.MatchDayContext(festival.DayContext{
		Sunrise:   festival.DayAngas{TithiNumber: 9, LunarMonth: 7},
		Pradosh:   festival.DayAngas{TithiNumber: 10, LunarMonth: 7},
		Madhyahna: festival.DayAngas{TithiNumber: 9, LunarMonth: 7},
		Aparahna:  festival.DayAngas{TithiNumber: 10, LunarMonth: 7},
	})
	ids = map[string]bool{}
	for _, x := range m {
		ids[x.ID] = true
	}
	if !ids["dashami-aparahna"] {
		t.Fatalf("aparahna %+v", m)
	}
	// Aparahna Dashami on two civil days → only the first (puurvaviddha).
	m = col.MatchDayContext(festival.DayContext{
		Sunrise:      festival.DayAngas{TithiNumber: 10, LunarMonth: 7},
		Aparahna:     festival.DayAngas{TithiNumber: 10, LunarMonth: 7},
		PrevAparahna: festival.DayAngas{TithiNumber: 10, LunarMonth: 7},
	})
	for _, x := range m {
		if x.ID == "dashami-aparahna" {
			t.Fatalf("expected aparahna vriddhi skip, got %+v", m)
		}
	}
}
