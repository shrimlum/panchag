package festival_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shrimlum/panchang/internal/festival"
)

func TestSharadNavaratriCookbookKaalas(t *testing.T) {
	col := loadCatalog(t)
	want := map[string]struct {
		month, anga int
		kaala       string
		fb          string
	}{
		"ghatasthapana":              {7, 1, "सूर्योदयः", ""},
		"sharad-navaratri-pratipada": {7, 1, "सूर्योदयः", ""},
		"maha-ashtami":               {7, 8, "मध्याह्नः", "सूर्योदयः"},
		"maha-navami":                {7, 9, "मध्याह्नः", "सूर्योदयः"},
		"vijayadashami":              {7, 10, "अपराह्णः", ""},
	}
	for id, w := range want {
		r, ok := col.Get(id)
		if !ok {
			t.Fatalf("missing %s", id)
		}
		if r.Timing.MonthNumber != w.month || r.Timing.AngaNumber != w.anga {
			t.Errorf("%s month/anga=%d/%d want %d/%d", id, r.Timing.MonthNumber, r.Timing.AngaNumber, w.month, w.anga)
		}
		if r.Timing.Kaala != w.kaala {
			t.Errorf("%s kaala=%q want %q", id, r.Timing.Kaala, w.kaala)
		}
		if w.fb != "" {
			if len(r.Timing.KaalaFallbacks) == 0 || r.Timing.KaalaFallbacks[0] != w.fb {
				t.Errorf("%s fallbacks=%v want %q", id, r.Timing.KaalaFallbacks, w.fb)
			}
		}
	}
}

func TestYamapanchakCookbookKaalas(t *testing.T) {
	col := loadCatalog(t)
	want := map[string]struct {
		kaala string
		fb    string // first fallback, optional
	}{
		// Day 1 evening: Trayodashi at Pradosh (Yama Deepam / Dhanteras evening)
		"dhanteras":   {kaala: "प्रदोषः", fb: "सूर्योदयः"},
		"yama-deepam": {kaala: "प्रदोषः", fb: "सूर्योदयः"},
		"kaag-tihar":  {kaala: "सूर्योदयः"}, // Nepal day-1 crow worship (daytime calendar)
		// Day 2: Chaturdashi civil day; pre-sunrise snana is muhurta on that day
		"naraka-chaturdashi": {kaala: "सूर्योदयः"},
		"kukur-tihar":        {kaala: "सूर्योदयः"},
		// Day 3: Amavasya at Pradosh
		"diwali":           {kaala: "प्रदोषः", fb: "निशीथः"},
		"gai-tihar":        {kaala: "प्रदोषः", fb: "निशीथः"},
		"tihar-laxmi-puja": {kaala: "प्रदोषः", fb: "निशीथः"},
		// Days 4–5: daytime Pratipada / Dwitiya
		"govardhan-puja": {kaala: "मध्याह्नः", fb: "सूर्योदयः"},
		"goru-tihar":     {kaala: "मध्याह्नः", fb: "सूर्योदयः"},
		"mha-puja":       {kaala: "मध्याह्नः", fb: "सूर्योदयः"},
		"bhai-dooj":      {kaala: "मध्याह्नः", fb: "सूर्योदयः"},
		"bhai-tika":      {kaala: "मध्याह्नः", fb: "सूर्योदयः"},
	}
	for id, w := range want {
		r, ok := col.Get(id)
		if !ok {
			t.Fatalf("missing %s", id)
		}
		if r.Timing.Kaala != w.kaala {
			t.Errorf("%s kaala=%q want %q", id, r.Timing.Kaala, w.kaala)
		}
		if w.fb != "" {
			if len(r.Timing.KaalaFallbacks) == 0 || r.Timing.KaalaFallbacks[0] != w.fb {
				t.Errorf("%s fallbacks=%v want first %q", id, r.Timing.KaalaFallbacks, w.fb)
			}
		}
	}
}

func TestYamapanchakFiveDays(t *testing.T) {
	col := loadCatalog(t)
	cases := []struct {
		month int
		tithi int
		want  []string
	}{
		// Days 1–3: amanta Ashwin Krishna → Amavasya (purnimanta “Kartika”)
		{7, 28, []string{"kaag-tihar", "dhanteras", "yama-deepam"}},
		{7, 29, []string{"kukur-tihar", "naraka-chaturdashi"}},
		{7, 30, []string{"gai-tihar", "tihar-laxmi-puja", "diwali"}},
		// Days 4–5: amanta Kartika Shukla
		{8, 1, []string{"goru-tihar", "mha-puja", "govardhan-puja"}},
		{8, 2, []string{"bhai-tika", "bhai-dooj"}},
	}
	for _, tc := range cases {
		m := col.MatchDay(festival.DayAngas{LunarMonth: tc.month, TithiNumber: tc.tithi})
		ids := matchIDs(m)
		for _, id := range tc.want {
			if !ids[id] {
				t.Fatalf("month %d tithi %d missing %s: %+v", tc.month, tc.tithi, id, m)
			}
		}
	}
	// Wrong month must not fire early Yamapanchak days.
	wrong := matchIDs(col.MatchDay(festival.DayAngas{LunarMonth: 8, TithiNumber: 30}))
	if wrong["gai-tihar"] || wrong["diwali"] || wrong["kaag-tihar"] {
		t.Fatalf("Kartika Amavasya must not match Ashwin Yamapanchak days: %+v", wrong)
	}
}

func TestHolikaDrikPriorityUsesObservesFlag(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "festivals.tsv")
	content := strings.Join([]string{
		"id\tname_en\tname_sa\ttags\tmonth_type\tmonth_number\tanga_type\tanga_number\tkaala\tkaala_fallbacks\tpriority\tadhika_maasa_handling\tanchor_festival_id\toffset\tdescription_en",
		"holi-holika\tHolika\t\t\tlunar_month\t12\ttithi\t15\tप्रदोषः\tनिशीथः\tholika_drik\tnija_only\t\t0\t",
	}, "\n") + "\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	col, err := festival.LoadTSV(path)
	if err != nil {
		t.Fatal(err)
	}
	r, ok := col.Get("holi-holika")
	if !ok || !strings.EqualFold(r.Timing.Priority, "holika_drik") {
		t.Fatalf("priority=%q", r.Timing.Priority)
	}
	if matchIDs(col.MatchDayContext(festival.DayContext{}))["holi-holika"] {
		t.Fatal("should not match without HolikaObserves")
	}
	if !matchIDs(col.MatchDayContext(festival.DayContext{HolikaObserves: true}))["holi-holika"] {
		t.Fatal("expected holi-holika when HolikaObserves")
	}
}
