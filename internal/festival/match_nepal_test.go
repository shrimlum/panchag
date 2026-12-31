package festival_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shrimlum/panchang/internal/festival"
)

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
