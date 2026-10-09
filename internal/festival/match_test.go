package festival_test

import (
	"os"
	"path/filepath"
	"slices"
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

func TestKrishnaJanmashtamiSmartaNishitaRohini(t *testing.T) {
	col := loadCatalog(t)
	r, ok := col.Get("krishna-janmashtami")
	if !ok {
		t.Fatal("missing krishna-janmashtami")
	}
	if r.Timing.Kaala != "निशीथः" {
		t.Fatalf("kaala=%q want निशीथः (Smarta Nishita)", r.Timing.Kaala)
	}
	if !strings.EqualFold(r.Timing.Priority, "janmashtami_smarta") {
		t.Fatalf("priority=%q want janmashtami_smarta", r.Timing.Priority)
	}
	// CHI-style: Saptami sunrise, Ashtami+Rohini at Nishita → Smarta; not Vaishnava.
	night := festival.DayContext{
		Sunrise:     festival.DayAngas{TithiNumber: 22, LunarMonth: 5},
		Nishita:     festival.DayAngas{TithiNumber: 23, NakshatraNumber: 4, LunarMonth: 5},
		PrevNishita: festival.DayAngas{TithiNumber: 22, NakshatraNumber: 3, LunarMonth: 5},
		NextNishita: festival.DayAngas{TithiNumber: 24, NakshatraNumber: 5, LunarMonth: 5},
	}
	ids := matchIDs(col.MatchDayContext(night))
	if !ids["krishna-janmashtami"] {
		t.Fatalf("Smarta should observe Ashtami+Rohini Nishita on Saptami civil day; got %v", ids)
	}
	if ids["krishna-janmashtami-vaishnava"] {
		t.Fatalf("Vaishnava must reject Saptami sunrise; got %v", ids)
	}
}

func TestKrishnaJanmashtamiVaishnavaRejectsSaptami(t *testing.T) {
	col := loadCatalog(t)
	r, ok := col.Get("krishna-janmashtami-vaishnava")
	if !ok {
		t.Fatal("missing krishna-janmashtami-vaishnava")
	}
	if r.Timing.Kaala != "सूर्योदयः" {
		t.Fatalf("kaala=%q want सूर्योदयः", r.Timing.Kaala)
	}
	if !strings.EqualFold(r.Timing.Priority, "janmashtami_vaishnava") {
		t.Fatalf("priority=%q want janmashtami_vaishnava", r.Timing.Priority)
	}
	// Next day: Ashtami sunrise → Vaishnava; Nishita Navami (Ashtami already taken) → no Smarta.
	day := festival.DayContext{
		Sunrise:     festival.DayAngas{TithiNumber: 23, LunarMonth: 5},
		Nishita:     festival.DayAngas{TithiNumber: 24, NakshatraNumber: 5, LunarMonth: 5},
		PrevNishita: festival.DayAngas{TithiNumber: 23, NakshatraNumber: 4, LunarMonth: 5},
		NextNishita: festival.DayAngas{TithiNumber: 25, NakshatraNumber: 6, LunarMonth: 5},
	}
	ids := matchIDs(col.MatchDayContext(day))
	if !ids["krishna-janmashtami-vaishnava"] {
		t.Fatalf("Vaishnava Ashtami sunrise; got %v", ids)
	}
	if ids["krishna-janmashtami"] {
		t.Fatalf("Smarta should stay on prior Rohini Nishita night; got %v", ids)
	}
}

func TestKrishnaJanmashtamiDrik2027UdayaJoin(t *testing.T) {
	col := loadCatalog(t)
	// Saptami sunrise, bare Ashtami Nishita, next sunrise Ashtami, next Nishita Rohini-only,
	// Jayanti on next Madhyahna → defer (Drik 2027 single date).
	night1 := festival.DayContext{
		Sunrise:      festival.DayAngas{TithiNumber: 22, LunarMonth: 5},
		Nishita:      festival.DayAngas{TithiNumber: 23, NakshatraNumber: 3, LunarMonth: 5},
		PrevNishita:  festival.DayAngas{TithiNumber: 22, NakshatraNumber: 2, LunarMonth: 5},
		NextNishita:  festival.DayAngas{TithiNumber: 24, NakshatraNumber: 4, LunarMonth: 5},
		NextSunrise:  festival.DayAngas{TithiNumber: 23, NakshatraNumber: 3, LunarMonth: 5},
		NextMadhyahna: festival.DayAngas{TithiNumber: 23, NakshatraNumber: 4, LunarMonth: 5},
	}
	if matchIDs(col.MatchDayContext(night1))["krishna-janmashtami"] {
		t.Fatal("bare Ashtami on Saptami sunrise must defer when Jayanti exists (Drik 2027)")
	}
	// Udaya Ashtami day after deferred bare Nishita → Smarta + Vaishnava same civil day.
	day2 := festival.DayContext{
		Sunrise:     festival.DayAngas{TithiNumber: 23, NakshatraNumber: 3, LunarMonth: 5},
		Madhyahna:   festival.DayAngas{TithiNumber: 23, NakshatraNumber: 4, LunarMonth: 5},
		Nishita:     festival.DayAngas{TithiNumber: 24, NakshatraNumber: 4, LunarMonth: 5},
		PrevSunrise: festival.DayAngas{TithiNumber: 22, LunarMonth: 5},
		PrevNishita: festival.DayAngas{TithiNumber: 23, NakshatraNumber: 3, LunarMonth: 5},
		NextNishita: festival.DayAngas{TithiNumber: 25, NakshatraNumber: 5, LunarMonth: 5},
		NextSunrise: festival.DayAngas{TithiNumber: 24, LunarMonth: 5},
	}
	ids := matchIDs(col.MatchDayContext(day2))
	if !ids["krishna-janmashtami"] {
		t.Fatal("Smarta Udaya-join should observe Ashtami sunrise day")
	}
	if !ids["krishna-janmashtami-vaishnava"] {
		t.Fatal("Vaishnava should observe Ashtami sunrise day")
	}
}

func TestKrishnaJanmashtamiKeepsBareWhenNoJayanti(t *testing.T) {
	col := loadCatalog(t)
	// CHI 2017-style: same Nishita shape as 2027 deferral, but Rohini never meets Ashtami.
	night1 := festival.DayContext{
		Sunrise:     festival.DayAngas{TithiNumber: 22, LunarMonth: 5},
		Nishita:     festival.DayAngas{TithiNumber: 23, NakshatraNumber: 3, LunarMonth: 5},
		PrevNishita: festival.DayAngas{TithiNumber: 22, NakshatraNumber: 2, LunarMonth: 5},
		NextNishita: festival.DayAngas{TithiNumber: 24, NakshatraNumber: 4, LunarMonth: 5},
		NextSunrise: festival.DayAngas{TithiNumber: 23, NakshatraNumber: 3, LunarMonth: 5},
		NextMadhyahna: festival.DayAngas{TithiNumber: 23, NakshatraNumber: 3, LunarMonth: 5},
		NextAparahna:  festival.DayAngas{TithiNumber: 24, NakshatraNumber: 3, LunarMonth: 5},
	}
	if !matchIDs(col.MatchDayContext(night1))["krishna-janmashtami"] {
		t.Fatal("bare Ashtami without Jayanti must stay on Saptami civil day (Drik CHI 2017)")
	}
	day2 := festival.DayContext{
		Sunrise:     festival.DayAngas{TithiNumber: 23, NakshatraNumber: 3, LunarMonth: 5},
		Madhyahna:   festival.DayAngas{TithiNumber: 23, NakshatraNumber: 3, LunarMonth: 5},
		Nishita:     festival.DayAngas{TithiNumber: 24, NakshatraNumber: 4, LunarMonth: 5},
		PrevSunrise: festival.DayAngas{TithiNumber: 22, LunarMonth: 5},
		PrevNishita: festival.DayAngas{TithiNumber: 23, NakshatraNumber: 3, LunarMonth: 5},
		NextNishita: festival.DayAngas{TithiNumber: 25, NakshatraNumber: 5, LunarMonth: 5},
		NextSunrise: festival.DayAngas{TithiNumber: 24, LunarMonth: 5},
	}
	ids := matchIDs(col.MatchDayContext(day2))
	if ids["krishna-janmashtami"] {
		t.Fatal("must not Udaya-join Smarta when Jayanti never exists")
	}
	if !ids["krishna-janmashtami-vaishnava"] {
		t.Fatal("Vaishnava still observes Ashtami sunrise")
	}
}

func TestKrishnaJanmashtamiSmartaPrefersRohiniAmongAshtamiNights(t *testing.T) {
	col := loadCatalog(t)
	// Two Ashtami Nishita nights: night1 without Rohini → defer; night2 with Rohini → take.
	night1 := festival.DayContext{
		Sunrise:     festival.DayAngas{TithiNumber: 22, LunarMonth: 5},
		Nishita:     festival.DayAngas{TithiNumber: 23, NakshatraNumber: 3, LunarMonth: 5},
		PrevNishita: festival.DayAngas{TithiNumber: 22, NakshatraNumber: 2, LunarMonth: 5},
		NextNishita: festival.DayAngas{TithiNumber: 23, NakshatraNumber: 4, LunarMonth: 5},
	}
	night2 := festival.DayContext{
		Sunrise:     festival.DayAngas{TithiNumber: 23, LunarMonth: 5},
		Nishita:     festival.DayAngas{TithiNumber: 23, NakshatraNumber: 4, LunarMonth: 5},
		PrevNishita: festival.DayAngas{TithiNumber: 23, NakshatraNumber: 3, LunarMonth: 5},
		NextNishita: festival.DayAngas{TithiNumber: 24, NakshatraNumber: 5, LunarMonth: 5},
	}
	if matchIDs(col.MatchDayContext(night1))["krishna-janmashtami"] {
		t.Fatal("first Ashtami Nishita without Rohini should defer")
	}
	if !matchIDs(col.MatchDayContext(night2))["krishna-janmashtami"] {
		t.Fatal("Ashtami+Rohini Nishita should observe Smarta")
	}
}

func TestKrishnaJanmashtamiVaishnavaUttaraOnVriddhi(t *testing.T) {
	col := loadCatalog(t)
	day1 := festival.DayContext{
		Sunrise:     festival.DayAngas{TithiNumber: 23, LunarMonth: 5},
		NextSunrise: festival.DayAngas{TithiNumber: 23, LunarMonth: 5},
	}
	day2 := festival.DayContext{
		Sunrise:     festival.DayAngas{TithiNumber: 23, LunarMonth: 5},
		PrevSunrise: festival.DayAngas{TithiNumber: 23, LunarMonth: 5},
		NextSunrise: festival.DayAngas{TithiNumber: 24, LunarMonth: 5},
	}
	if matchIDs(col.MatchDayContext(day1))["krishna-janmashtami-vaishnava"] {
		t.Fatal("first of two Ashtami sunrises should defer (uttara)")
	}
	if !matchIDs(col.MatchDayContext(day2))["krishna-janmashtami-vaishnava"] {
		t.Fatal("last Ashtami sunrise should observe Vaishnava")
	}
}

func TestKrishnaJanmashtamiSmartaPuurvaBareAshtami(t *testing.T) {
	col := loadCatalog(t)
	night1 := festival.DayContext{
		Sunrise:     festival.DayAngas{TithiNumber: 22, LunarMonth: 5},
		Nishita:     festival.DayAngas{TithiNumber: 23, NakshatraNumber: 3, LunarMonth: 5},
		PrevNishita: festival.DayAngas{TithiNumber: 22, NakshatraNumber: 2, LunarMonth: 5},
		NextNishita: festival.DayAngas{TithiNumber: 23, NakshatraNumber: 3, LunarMonth: 5},
	}
	night2 := festival.DayContext{
		Sunrise:     festival.DayAngas{TithiNumber: 23, LunarMonth: 5},
		Nishita:     festival.DayAngas{TithiNumber: 23, NakshatraNumber: 3, LunarMonth: 5},
		PrevNishita: festival.DayAngas{TithiNumber: 23, NakshatraNumber: 3, LunarMonth: 5},
		NextNishita: festival.DayAngas{TithiNumber: 24, NakshatraNumber: 5, LunarMonth: 5},
	}
	if !matchIDs(col.MatchDayContext(night1))["krishna-janmashtami"] {
		t.Fatal("first bare Ashtami Nishita should observe")
	}
	if matchIDs(col.MatchDayContext(night2))["krishna-janmashtami"] {
		t.Fatal("second bare Ashtami Nishita should defer")
	}
}

func TestMahaShivaratriNishitaChaturdashiUttaraviddha(t *testing.T) {
	col := loadCatalog(t)
	r, ok := col.Get("maha-shivaratri")
	if !ok {
		t.Fatal("missing maha-shivaratri")
	}
	if r.Timing.Kaala != "निशीथः" {
		t.Fatalf("kaala=%q want निशीथः", r.Timing.Kaala)
	}
	if r.Timing.AngaNumber != 29 || r.Timing.MonthNumber != 11 {
		t.Fatalf("want Magha Krishna Chaturdashi (11/29); month=%d anga=%d", r.Timing.MonthNumber, r.Timing.AngaNumber)
	}
	if !strings.EqualFold(r.Timing.Priority, "uttaraviddha") {
		t.Fatalf("priority=%q want uttaraviddha (last Nishita night when Chaturdashi spans two)", r.Timing.Priority)
	}
	// CHI 2028-style: Chaturdashi at Nishita on night1 and night2 → only night2.
	chatur := festival.DayAngas{TithiNumber: 29, LunarMonth: 11}
	trayo := festival.DayAngas{TithiNumber: 28, LunarMonth: 11}
	amavas := festival.DayAngas{TithiNumber: 30, LunarMonth: 11}
	night1 := col.MatchDayContext(festival.DayContext{
		Sunrise: trayo, Nishita: chatur, PrevNishita: trayo, NextNishita: chatur,
	})
	for _, x := range night1 {
		if x.ID == "maha-shivaratri" {
			t.Fatalf("first Nishita night must defer when next Nishita also has Chaturdashi; got %+v", night1)
		}
	}
	night2 := col.MatchDayContext(festival.DayContext{
		Sunrise: chatur, Nishita: chatur, PrevNishita: chatur, NextNishita: amavas,
	})
	found := false
	for _, x := range night2 {
		if x.ID == "maha-shivaratri" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("last Nishita night with Chaturdashi should observe; got %+v", night2)
	}
}

func TestAkshayaTritiyaUsesSunriseKaala(t *testing.T) {
	col := loadCatalog(t)
	r, ok := col.Get("akshaya-tritiya")
	if !ok {
		t.Fatal("missing akshaya-tritiya")
	}
	if r.Timing.Kaala != "मध्याह्नः" {
		t.Fatalf("akshaya kaala=%q want मध्याह्नः (Drik Tritiya-begin / midday)", r.Timing.Kaala)
	}
	if !slices.Contains(r.Timing.KaalaFallbacks, "सूर्योदयः") {
		t.Fatalf("akshaya fallbacks=%v want सूर्योदयः", r.Timing.KaalaFallbacks)
	}
	if r.Timing.MonthNumber != 2 || r.Timing.AngaNumber != 3 {
		t.Fatalf("want Vaishakha(2) Shukla Tritiya(3); month=%d anga=%d", r.Timing.MonthNumber, r.Timing.AngaNumber)
	}
	// Madhyahna Tritiya after Dwitiya sunrise (KTM 2026-style) → observe that day.
	m := col.MatchDayContext(festival.DayContext{
		Sunrise:   festival.DayAngas{TithiNumber: 2, LunarMonth: 2},
		Madhyahna: festival.DayAngas{TithiNumber: 3, LunarMonth: 2},
	})
	if !matchIDs(m)["akshaya-tritiya"] {
		t.Fatalf("Madhyahna Tritiya should match akshaya; got %+v", m)
	}
	// Dwitiya all day must not match.
	m = col.MatchDayContext(festival.DayContext{
		Sunrise:   festival.DayAngas{TithiNumber: 2, LunarMonth: 2},
		Madhyahna: festival.DayAngas{TithiNumber: 2, LunarMonth: 2},
	})
	if matchIDs(m)["akshaya-tritiya"] {
		t.Fatalf("Dwitiya Madhyahna must not match akshaya")
	}
}

// Tritiya only at next sunrise (misses Madhyahna day1) → Udaya fallback on day 2.
func TestAkshayaTritiyaSelectsNextSunriseWhenTritiyaStartsAfterSunrise(t *testing.T) {
	col := loadCatalog(t)
	day1 := festival.DayAngas{TithiNumber: 2, LunarMonth: 2}
	day2 := festival.DayAngas{TithiNumber: 3, LunarMonth: 2}
	m1 := col.MatchDayContext(festival.DayContext{
		Sunrise: day1, Madhyahna: day1, NextSunrise: day2,
		PrevSunrise: festival.DayAngas{TithiNumber: 1, LunarMonth: 2},
	})
	if matchIDs(m1)["akshaya-tritiya"] {
		t.Fatalf("day1 without Tritiya at Madhyahna/sunrise must not observe; got %+v", m1)
	}
	m2 := col.MatchDayContext(festival.DayContext{
		Sunrise: day2, Madhyahna: festival.DayAngas{TithiNumber: 4, LunarMonth: 2},
		PrevSunrise: day1, PrevMadhyahna: day1,
		NextSunrise: festival.DayAngas{TithiNumber: 4, LunarMonth: 2},
	})
	if !matchIDs(m2)["akshaya-tritiya"] {
		t.Fatalf("day2 sunrise Tritiya (Udaya fallback) should observe; got %+v", m2)
	}
}

func TestAkshayaTritiyaNoDoubleFireAfterMadhyahnaDay(t *testing.T) {
	col := loadCatalog(t)
	// Day1 Madhyahna Tritiya observed; day2 sunrise still Tritiya must not also fire.
	day1Sun := festival.DayAngas{TithiNumber: 2, LunarMonth: 2}
	day1Mid := festival.DayAngas{TithiNumber: 3, LunarMonth: 2}
	day2Sun := festival.DayAngas{TithiNumber: 3, LunarMonth: 2}
	day2Mid := festival.DayAngas{TithiNumber: 4, LunarMonth: 2}
	m1 := col.MatchDayContext(festival.DayContext{
		Sunrise: day1Sun, Madhyahna: day1Mid, NextSunrise: day2Sun, NextMadhyahna: day2Mid,
	})
	if !matchIDs(m1)["akshaya-tritiya"] {
		t.Fatalf("day1 Madhyahna Tritiya should observe; got %+v", m1)
	}
	m2 := col.MatchDayContext(festival.DayContext{
		Sunrise: day2Sun, Madhyahna: day2Mid, PrevSunrise: day1Sun, PrevMadhyahna: day1Mid,
	})
	if matchIDs(m2)["akshaya-tritiya"] {
		t.Fatalf("day2 must not double-fire after day1 Madhyahna; got %+v", m2)
	}
}

func TestRadhashtamiUsesMadhyahnaKaala(t *testing.T) {
	col := loadCatalog(t)
	r, ok := col.Get("radhashtami")
	if !ok {
		t.Fatal("missing radhashtami")
	}
	if r.Timing.Kaala != "मध्याह्नः" {
		t.Fatalf("radha kaala=%q want मध्याह्नः", r.Timing.Kaala)
	}
	if !slices.Contains(r.Timing.KaalaFallbacks, "अपराह्णः") || !slices.Contains(r.Timing.KaalaFallbacks, "सूर्योदयः") {
		t.Fatalf("radha fallbacks=%v want अपराह्णः|सूर्योदयः", r.Timing.KaalaFallbacks)
	}
	// CHI 2019-style: Saptami sunrise, Ashtami at Madhyahna → observe.
	m := col.MatchDayContext(festival.DayContext{
		Sunrise:   festival.DayAngas{TithiNumber: 7, LunarMonth: 6},
		Madhyahna: festival.DayAngas{TithiNumber: 8, LunarMonth: 6},
	})
	if !matchIDs(m)["radhashtami"] {
		t.Fatalf("Madhyahna Ashtami should match radhashtami; got %+v", m)
	}
	// KTM 2020-style: Madhyahna still Saptami, Aparahna Ashtami → observe.
	m = col.MatchDayContext(festival.DayContext{
		Sunrise:   festival.DayAngas{TithiNumber: 7, LunarMonth: 6},
		Madhyahna: festival.DayAngas{TithiNumber: 7, LunarMonth: 6},
		Aparahna:  festival.DayAngas{TithiNumber: 8, LunarMonth: 6},
	})
	if !matchIDs(m)["radhashtami"] {
		t.Fatalf("Aparahna Ashtami fallback should match radhashtami; got %+v", m)
	}
	m = col.MatchDayContext(festival.DayContext{
		Sunrise:   festival.DayAngas{TithiNumber: 7, LunarMonth: 6},
		Madhyahna: festival.DayAngas{TithiNumber: 7, LunarMonth: 6},
		Aparahna:  festival.DayAngas{TithiNumber: 7, LunarMonth: 6},
	})
	if matchIDs(m)["radhashtami"] {
		t.Fatalf("Saptami all daytime must not match radhashtami")
	}
}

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

func TestAnnualCatalogRowsMatch(t *testing.T) {
	col := loadCatalog(t)
	if len(col.Rules) < 50 {
		t.Fatalf("catalog size=%d want >=50", len(col.Rules))
	}
	annual := 0
	for _, r := range col.Rules {
		if r.Timing.AnchorFestivalID != "" {
			continue // relative — covered separately
		}
		if r.Timing.MonthNumber == 0 {
			continue // monthly generics
		}
		annual++
		t.Run(r.ID, func(t *testing.T) {
			day := festival.DayAngas{
				TithiNumber:     r.Timing.AngaNumber,
				NakshatraNumber: r.Timing.AngaNumber,
				YogaNumber:      r.Timing.AngaNumber,
				LunarMonth:      r.Timing.MonthNumber,
				SolarMonth:      r.Timing.MonthNumber,
				WeekdayIndex:    r.Timing.AngaNumber - 1,
			}
			if day.WeekdayIndex < 0 {
				day.WeekdayIndex = 0
			}
			if strings.EqualFold(r.Timing.AngaType, "sankranti") {
				day.SankrantiInto = r.Timing.AngaNumber
				day.SolarMonth = r.Timing.MonthNumber
				if day.SolarMonth == 0 {
					day.SolarMonth = r.Timing.AngaNumber
				}
			}
			ctx := festival.DayContext{Sunrise: day, Nishita: day, Arunodaya: day, Pradosh: day}
			if strings.EqualFold(strings.TrimSpace(r.Timing.Priority), "vaishnava") ||
				strings.EqualFold(strings.TrimSpace(r.Timing.Priority), "vaisnava") {
				prev := day
				prev.TithiNumber = r.Timing.AngaNumber - 1
				ctx.PrevArunodaya = prev
			}
			if strings.EqualFold(strings.TrimSpace(r.Timing.Priority), "holika_drik") ||
				strings.EqualFold(strings.TrimSpace(r.Timing.Priority), "drik_holika") {
				ctx.HolikaObserves = true
			}
			m := col.MatchDayContext(ctx)
			found := false
			for _, x := range m {
				if x.ID == r.ID {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("rule did not match synthetic day; got %+v", m)
			}
		})
	}
	if annual < 20 {
		t.Fatalf("annual rules=%d want >=20", annual)
	}
}

func TestSwasthaniBrataPaushaToMaghaPurnima(t *testing.T) {
	col := loadCatalog(t)
	start := col.MatchDay(festival.DayAngas{TithiNumber: 15, LunarMonth: 10})
	end := col.MatchDay(festival.DayAngas{TithiNumber: 15, LunarMonth: 11})
	has := func(ms []festival.Match, id string) bool {
		for _, m := range ms {
			if m.ID == id {
				return true
			}
		}
		return false
	}
	if !has(start, "swasthani-brata-arambha") {
		t.Fatalf("start %+v", start)
	}
	if !has(end, "swasthani-brata-samapti") {
		t.Fatalf("end %+v", end)
	}
}

// Sorha Shraddha (सोह्र श्राद्ध / Pitru Paksha): Bhadrapada Purnima → Bhadrapada Amavasya (amanta).
func TestSorhaShraddhaBhadrapadaPurnimaToAmavasya(t *testing.T) {
	col := loadCatalog(t)
	start := col.MatchDay(festival.DayAngas{TithiNumber: 15, LunarMonth: 6})
	end := col.MatchDay(festival.DayAngas{TithiNumber: 30, LunarMonth: 6})
	if !matchIDs(start)["sorha-shraddha-arambha"] {
		t.Fatalf("Bhadrapada Purnima missing sorha-shraddha-arambha: %+v", start)
	}
	if !matchIDs(end)["sorha-shraddha-samapti"] {
		t.Fatalf("Bhadrapada Amavasya missing sorha-shraddha-samapti: %+v", end)
	}
	var arambhaTags []string
	for _, m := range start {
		if m.ID == "sorha-shraddha-arambha" {
			arambhaTags = m.Tags
			break
		}
	}
	hasVrat, hasDeath := false, false
	for _, tag := range arambhaTags {
		switch tag {
		case "Vratam":
			hasVrat = true
		case "Pitru", "Shraddha":
			hasDeath = true
		}
	}
	if !hasVrat || !hasDeath {
		t.Fatalf("want Vratam + Pitru/Shraddha tags for fasting/death side, got %+v", arambhaTags)
	}
	wrong := matchIDs(col.MatchDay(festival.DayAngas{TithiNumber: 15, LunarMonth: 7}))
	if wrong["sorha-shraddha-arambha"] {
		t.Fatalf("Ashwin Purnima must not start Sorha Shraddha: %+v", wrong)
	}
}

// Kathmandu 2027-02-20/21: Magha Purnima is kshaya at sunrise (14→16).
// Samapti must still land on the Chaturdashi sunrise day when NextSunrise is set.
func TestSwasthaniSamaptiKshayaPurnima(t *testing.T) {
	col := loadCatalog(t)
	cal := col.MatchCalendar([]festival.DayContext{
		{Sunrise: festival.DayAngas{TithiNumber: 14, LunarMonth: 11}},
		{Sunrise: festival.DayAngas{TithiNumber: 16, LunarMonth: 11}},
	})
	if !matchIDs(cal[0])["swasthani-brata-samapti"] {
		t.Fatalf("kshaya Magha Purnima day0 want samapti, got %+v", cal[0])
	}
	if matchIDs(cal[1])["swasthani-brata-samapti"] {
		t.Fatalf("Pratipada day must not also match samapti: %+v", cal[1])
	}
	if !matchIDs(cal[0])["purnima"] {
		t.Fatalf("monthly purnima should also observe on kshaya day: %+v", cal[0])
	}
}

func TestGaiJatraDayAfterJanaiPurnima(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "festivals.tsv")
	content := strings.Join([]string{
		"id\tname_en\tname_sa\ttags\tmonth_type\tmonth_number\tanga_type\tanga_number\tkaala\tpriority\tadhika_maasa_handling\tanchor_festival_id\toffset\tdescription_en",
		"janai-purnima\tJanai Purnima\t\t\tlunar_month\t0\ttithi\t15\tसूर्योदयः\tpuurvaviddha\tnija_only\t\t0\t",
		"gai-jatra\tGai Jatra\t\t\t\t0\t\t0\t\t\t\tjanai-purnima\t1\t",
	}, "\n") + "\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	col, err := festival.LoadTSV(path)
	if err != nil {
		t.Fatal(err)
	}
	days := []festival.DayContext{
		{Sunrise: festival.DayAngas{TithiNumber: 15}},
		{Sunrise: festival.DayAngas{TithiNumber: 16}},
	}
	cal := col.MatchCalendar(days)
	if len(cal[0]) != 1 || cal[0][0].ID != "janai-purnima" {
		t.Fatalf("purnima %+v", cal[0])
	}
	if len(cal[1]) != 1 || cal[1][0].ID != "gai-jatra" || cal[1][0].Anga != "relative" {
		t.Fatalf("gai-jatra %+v", cal[1])
	}
}

func TestIndraJatraBhadrapadaShuklaDwadashi(t *testing.T) {
	col := loadCatalog(t)
	m := col.MatchDay(festival.DayAngas{TithiNumber: 12, LunarMonth: 6})
	found := false
	for _, x := range m {
		if x.ID == "indra-jatra" {
			found = true
		}
	}
	if !found {
		t.Fatalf("%+v", m)
	}
	m = col.MatchDay(festival.DayAngas{TithiNumber: 12, LunarMonth: 5})
	for _, x := range m {
		if x.ID == "indra-jatra" {
			t.Fatalf("should not match wrong month: %+v", m)
		}
	}
}

// Nepali civic “Chaitra/Baisakh/Bhadra Aunsi” is the purnimanta label; festival month_number is amanta.
func TestNepaliAunsiAmantaMonths(t *testing.T) {
	col := loadCatalog(t)

	kushe := matchIDs(col.MatchDay(festival.DayAngas{LunarMonth: 5, TithiNumber: 30}))
	if !kushe["kushe-aunsi"] {
		t.Fatalf("Shravana Amavasya missing kushe-aunsi: %+v", kushe)
	}
	wrongKushe := matchIDs(col.MatchDay(festival.DayAngas{LunarMonth: 6, TithiNumber: 30}))
	if wrongKushe["kushe-aunsi"] {
		t.Fatalf("Bhadrapada Amavasya must not match kushe-aunsi (Mahalaya): %+v", wrongKushe)
	}

	mata := matchIDs(col.MatchDay(festival.DayAngas{LunarMonth: 1, TithiNumber: 30}))
	if !mata["mata-tirtha-aunsi"] {
		t.Fatalf("Chaitra Amavasya missing mata-tirtha-aunsi: %+v", mata)
	}
	if mata["ghode-jatra"] {
		t.Fatalf("Mata Tirtha day must not also match ghode-jatra: %+v", mata)
	}
	wrongMata := matchIDs(col.MatchDay(festival.DayAngas{LunarMonth: 2, TithiNumber: 30}))
	if wrongMata["mata-tirtha-aunsi"] {
		t.Fatalf("Vaishakha Amavasya must not match mata-tirtha-aunsi: %+v", wrongMata)
	}

	ghode := matchIDs(col.MatchDay(festival.DayAngas{LunarMonth: 12, TithiNumber: 30}))
	if !ghode["ghode-jatra"] {
		t.Fatalf("Phalguna Amavasya missing ghode-jatra: %+v", ghode)
	}
	wrongGhode := matchIDs(col.MatchDay(festival.DayAngas{LunarMonth: 1, TithiNumber: 30}))
	if wrongGhode["ghode-jatra"] {
		t.Fatalf("Chaitra Amavasya must not match ghode-jatra: %+v", wrongGhode)
	}
}

func TestGhodeJatraPhalgunaAmavasya(t *testing.T) {
	col := loadCatalog(t)
	// Civic “Chaitra Aunsi” = purnimanta Chaitra Amavasya = amanta Phalguna (12).
	m := col.MatchDay(festival.DayAngas{TithiNumber: 30, LunarMonth: 12})
	found := false
	for _, x := range m {
		if x.ID == "ghode-jatra" {
			found = true
		}
	}
	if !found {
		t.Fatalf("%+v", m)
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

func TestLoadTSVErrors(t *testing.T) {
	dir := t.TempDir()
	badHeader := filepath.Join(dir, "bad.tsv")
	if err := os.WriteFile(badHeader, []byte("name_en\tfoo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := festival.LoadTSV(badHeader); err == nil {
		t.Fatal("expected missing id error")
	}

	dup := filepath.Join(dir, "dup.tsv")
	body := "id\tname_en\tname_sa\ttags\tmonth_type\tmonth_number\tanga_type\tanga_number\tkaala\tpriority\tadhika_maasa_handling\tanchor_festival_id\toffset\tdescription_en\n" +
		"a\tA\t\t\tlunar_month\t0\ttithi\t1\t\t\t\t\t0\t\n" +
		"a\tA2\t\t\tlunar_month\t0\ttithi\t2\t\t\t\t\t0\t\n"
	if err := os.WriteFile(dup, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := festival.LoadTSV(dup); err == nil {
		t.Fatal("expected duplicate id error")
	}
}

func TestTSVIdentityRoundTrip(t *testing.T) {
	src := loadCatalog(t)
	dir := t.TempDir()
	tsv := filepath.Join(dir, "festivals.tsv")
	if err := festival.WriteTSV(tsv, src); err != nil {
		t.Fatal(err)
	}
	fromTSV, err := festival.LoadTSV(tsv)
	if err != nil {
		t.Fatal(err)
	}
	if len(fromTSV.Rules) != len(src.Rules) {
		t.Fatalf("tsv=%d src=%d", len(fromTSV.Rules), len(src.Rules))
	}
	for _, r := range src.Rules {
		got, ok := fromTSV.Get(r.ID)
		if !ok {
			t.Fatalf("missing %s", r.ID)
		}
		if got.Timing.AngaNumber != r.Timing.AngaNumber || got.DisplayName() != r.DisplayName() {
			t.Fatalf("%s: got %+v want %+v", r.ID, got, r)
		}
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

func matchIDs(m []festival.Match) map[string]bool {
	out := map[string]bool{}
	for _, x := range m {
		out[x.ID] = true
	}
	return out
}

func TestHariyaliVsHaritalika(t *testing.T) {
	col := loadCatalog(t)
	shravana := col.MatchDay(festival.DayAngas{LunarMonth: 5, TithiNumber: 3})
	ids := matchIDs(shravana)
	if !ids["hariyali-teej"] {
		t.Fatalf("Shravana Tritiya missing hariyali-teej: %+v", shravana)
	}
	if ids["haritalika-teej"] {
		t.Fatalf("Haritalika must not match Shravana: %+v", shravana)
	}
	bhadra := col.MatchDay(festival.DayAngas{LunarMonth: 6, TithiNumber: 3})
	ids = matchIDs(bhadra)
	if !ids["haritalika-teej"] {
		t.Fatalf("Bhadrapada Tritiya missing haritalika-teej: %+v", bhadra)
	}
	if ids["hariyali-teej"] {
		t.Fatalf("Hariyali must not match Bhadrapada: %+v", bhadra)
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

func TestSharadPurnimaAlsoKojagrat(t *testing.T) {
	col := loadCatalog(t)
	m := col.MatchDay(festival.DayAngas{LunarMonth: 7, TithiNumber: 15})
	found := false
	for _, x := range m {
		if x.ID == "sharad-purnima" {
			found = true
			if !strings.Contains(x.Name, "Kojagrat") && !strings.Contains(x.Name, "Sharad") {
				t.Fatalf("sharad-purnima name=%q want Sharad/Kojagrat", x.Name)
			}
		}
	}
	if !found {
		t.Fatalf("Ashwin Purnima missing sharad-purnima: %+v", m)
	}
}

func TestGovardhanAliases(t *testing.T) {
	col := loadCatalog(t)
	m := col.MatchDay(festival.DayAngas{LunarMonth: 8, TithiNumber: 1})
	ids := matchIDs(m)
	for _, id := range []string{"govardhan-puja", "goru-tihar", "mha-puja"} {
		if !ids[id] {
			t.Fatalf("Kartika Shukla Pratipada missing %s: %+v", id, m)
		}
	}
}

func TestFulpatiAndMahaSaptami(t *testing.T) {
	col := loadCatalog(t)
	m := col.MatchDay(festival.DayAngas{LunarMonth: 7, TithiNumber: 7})
	ids := matchIDs(m)
	if !ids["fulpati"] || !ids["maha-saptami"] {
		t.Fatalf("Ashwin Shukla Saptami want fulpati+maha-saptami: %+v", m)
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

func TestBatchABCatalogIDsPresent(t *testing.T) {
	col := loadCatalog(t)
	want := []string{
		"hariyali-teej", "balachaturdashi", "yomari-punhi", "gita-jayanti",
		"sithinakha", "gathamuga", "gunla-arambha", "maha-saptami",
		"goru-tihar", "mha-puja", "gai-tihar", "dhanteras", "naraka-chaturdashi", "shree-panchami",
		"saune-sombar", "magh-sombar",
		"holi-holika", "holi-hills", "holi-color",
	}
	have := map[string]bool{}
	for _, r := range col.Rules {
		have[r.ID] = true
	}
	for _, id := range want {
		if !have[id] {
			t.Fatalf("catalog missing id %s (rules=%d)", id, len(col.Rules))
		}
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
