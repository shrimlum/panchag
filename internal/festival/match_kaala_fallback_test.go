package festival_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shrimlum/panchang/internal/festival"
)

// Short daytime tithi: target prevails at sunrise but ends before Madhyahna/Aparahna.
// Drik still assigns Basanta/Ganesh/Vijaya to that civil day (KTM 2023 Basanta, KTM 2022 Vijaya).
func TestMatchKaalaFallbacksTryOrder(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "festivals.tsv")
	content := strings.Join([]string{
		"id\tname_en\tname_sa\ttags\tmonth_type\tmonth_number\tanga_type\tanga_number\tkaala\tkaala_fallbacks\tpriority\tadhika_maasa_handling\tanchor_festival_id\toffset\tdescription_en",
		"holika\tHolika\t\t\tlunar_month\t12\ttithi\t15\tप्रदोषः\tनिशीथः\tpuurvaviddha\tnija_only\t\t0\t",
		"diwali\tDiwali\t\t\tlunar_month\t7\ttithi\t30\tप्रदोषः\tनिशीथः\tuttaraviddha\tnija_only\t\t0\t",
	}, "\n") + "\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	col, err := festival.LoadTSV(path)
	if err != nil {
		t.Fatal(err)
	}
	// Pradosh misses Purnima; Nishita has it → Holika via fallback.
	m := col.MatchDayContext(festival.DayContext{
		Sunrise: festival.DayAngas{TithiNumber: 14, LunarMonth: 12},
		Pradosh: festival.DayAngas{TithiNumber: 14, LunarMonth: 12},
		Nishita: festival.DayAngas{TithiNumber: 15, LunarMonth: 12},
	})
	if len(m) != 1 || m[0].ID != "holika" {
		t.Fatalf("holika nishita fallback %+v", m)
	}
	// Pradosh misses Amavasya; Nishita has it → Diwali via Nishita fallback (uttaraviddha).
	m = col.MatchDayContext(festival.DayContext{
		Sunrise:     festival.DayAngas{TithiNumber: 29, LunarMonth: 7},
		Pradosh:     festival.DayAngas{TithiNumber: 29, LunarMonth: 7},
		Nishita:     festival.DayAngas{TithiNumber: 30, LunarMonth: 7},
		NextPradosh: festival.DayAngas{TithiNumber: 1, LunarMonth: 8},
		NextNishita: festival.DayAngas{TithiNumber: 1, LunarMonth: 8},
	})
	if len(m) != 1 || m[0].ID != "diwali" {
		t.Fatalf("diwali nishita fallback %+v", m)
	}
}

func TestMatchDaytimeKaalaFallsBackToSunriseWhenTithiEndsEarly(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "festivals.tsv")
	content := strings.Join([]string{
		"id\tname_en\tname_sa\ttags\tmonth_type\tmonth_number\tanga_type\tanga_number\tkaala\tpriority\tadhika_maasa_handling\tanchor_festival_id\toffset\tdescription_en",
		"basanta\tBasanta\t\t\tlunar_month\t11\ttithi\t5\tमध्याह्नः\tpuurvaviddha\tnija_only\t\t0\t",
		"vijaya\tVijaya\t\t\tlunar_month\t7\ttithi\t10\tअपराह्णः\tpuurvaviddha\tnija_only\t\t0\t",
		"ganesh\tGanesh\t\t\tlunar_month\t6\ttithi\t4\tमध्याह्नः\tpuurvaviddha\tnija_only\t\t0\t",
	}, "\n") + "\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	col, err := festival.LoadTSV(path)
	if err != nil {
		t.Fatal(err)
	}
	// Sunrise Panchami, Madhyahna already Shashthi.
	m := col.MatchDayContext(festival.DayContext{
		Sunrise:   festival.DayAngas{TithiNumber: 5, LunarMonth: 11},
		Madhyahna: festival.DayAngas{TithiNumber: 6, LunarMonth: 11},
	})
	if len(m) != 1 || m[0].ID != "basanta" {
		t.Fatalf("basanta short tithi %+v", m)
	}
	// Sunrise Dashami, Aparahna already Ekadashi.
	m = col.MatchDayContext(festival.DayContext{
		Sunrise:  festival.DayAngas{TithiNumber: 10, LunarMonth: 7},
		Aparahna: festival.DayAngas{TithiNumber: 11, LunarMonth: 7},
	})
	if len(m) != 1 || m[0].ID != "vijaya" {
		t.Fatalf("vijaya short tithi %+v", m)
	}
	// Sunrise Chaturthi, Madhyahna Panchami — still no ganesh (target never at Madhyahna nor sunrise-only fallback for wrong sunrise).
	m = col.MatchDayContext(festival.DayContext{
		Sunrise:   festival.DayAngas{TithiNumber: 4, LunarMonth: 6},
		Madhyahna: festival.DayAngas{TithiNumber: 5, LunarMonth: 6},
	})
	if len(m) != 1 || m[0].ID != "ganesh" {
		t.Fatalf("ganesh short tithi %+v", m)
	}
	// Must not fire when sunrise also lacks the target.
	m = col.MatchDayContext(festival.DayContext{
		Sunrise:   festival.DayAngas{TithiNumber: 3, LunarMonth: 6},
		Madhyahna: festival.DayAngas{TithiNumber: 5, LunarMonth: 6},
	})
	for _, x := range m {
		if x.ID == "ganesh" {
			t.Fatalf("ganesh must not match without sunrise/madhyahna Chaturthi %+v", m)
		}
	}
	// Vriddhi: second morning still has target at sunrise but Madhyahna moved on — skip.
	m = col.MatchDayContext(festival.DayContext{
		Sunrise:       festival.DayAngas{TithiNumber: 5, LunarMonth: 11},
		Madhyahna:     festival.DayAngas{TithiNumber: 6, LunarMonth: 11},
		PrevMadhyahna: festival.DayAngas{TithiNumber: 5, LunarMonth: 11},
	})
	for _, x := range m {
		if x.ID == "basanta" {
			t.Fatalf("basanta must not fire on second vriddhi morning %+v", m)
		}
	}
}
