package festival_test

import (
	"strings"
	"testing"

	"github.com/shrimlum/panchang/internal/festival"
)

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
