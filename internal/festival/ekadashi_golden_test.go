package festival_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
)

type ekadashiGoldenFile struct {
	Source    string `json:"source"`
	Locations map[string]struct {
		GeonameID int    `json:"geoname_id"`
		Timezone  string `json:"timezone"`
	} `json:"locations"`
	Years map[string]map[string]ekadashiGoldenYear `json:"years"`
}

type ekadashiGoldenYear struct {
	Smarta []ekadashiGoldenSmarta `json:"smarta"`
	Iskcon []ekadashiGoldenIskcon `json:"iskcon"`
}

type ekadashiGoldenSmarta struct {
	Date          string   `json:"date"`
	Name          string   `json:"name"`
	Paksha        string   `json:"paksha"`
	SmartaPrimary bool     `json:"smarta_primary"`
	Flags         []string `json:"flags"`
}

type ekadashiGoldenIskcon struct {
	Date   string `json:"date"`
	Name   string `json:"name"`
	Paksha string `json:"paksha"`
}

func loadEkadashiGoldens(t *testing.T) ekadashiGoldenFile {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	path := filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", "testdata", "drik", "ekadashi_dates_2016_2028.json"))
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var g ekadashiGoldenFile
	if err := json.Unmarshal(raw, &g); err != nil {
		t.Fatal(err)
	}
	return g
}

func TestDrikEkadashiGoldens2016_2028(t *testing.T) {
	g := loadEkadashiGoldens(t)
	if g.Locations["kathmandu"].GeonameID != 1283240 || g.Locations["chicago"].GeonameID != 4887398 {
		t.Fatalf("geonames %+v", g.Locations)
	}
	primary := 0
	iskcon := 0
	for _, loc := range []string{"kathmandu", "chicago"} {
		years := g.Years[loc]
		if len(years) != 13 {
			t.Fatalf("%s years=%d want 13", loc, len(years))
		}
		for y := 2016; y <= 2028; y = y + 1 {
			block, ok := years[strconv.Itoa(y)]
			if !ok {
				t.Fatalf("%s missing %d", loc, y)
			}
			nPrimary := 0
			for _, e := range block.Smarta {
				if e.SmartaPrimary {
					nPrimary++
					primary++
				}
			}
			if nPrimary < 23 || nPrimary > 26 {
				t.Fatalf("%s %d smarta primary=%d", loc, y, nPrimary)
			}
			if n := len(block.Iskcon); n < 23 || n > 26 {
				t.Fatalf("%s %d iskcon=%d", loc, y, n)
			}
			iskcon += len(block.Iskcon)
		}
	}
	if primary != 644 {
		t.Fatalf("smarta primary=%d want 644", primary)
	}
	if iskcon != 644 {
		t.Fatalf("iskcon=%d want 644", iskcon)
	}

	ktm := g.Years["kathmandu"]["2026"]
	if !goldenHasPrimary(ktm.Smarta, "2026-07-10") {
		t.Fatal("KTM 2026 Yogini begin-day 2026-07-10 missing as Smarta primary")
	}
	if goldenHasPrimary(ktm.Smarta, "2026-07-11") {
		t.Fatal("KTM 2026 Yogini Udaya 2026-07-11 must not be Smarta primary")
	}
	if !goldenHasIskcon(ktm.Iskcon, "2026-07-11") {
		t.Fatal("KTM 2026 Yogini ISKCON 2026-07-11 missing")
	}
	if !goldenHasPrimary(ktm.Smarta, "2026-08-23") {
		t.Fatal("KTM 2026 Vanjuli Putrada Smarta 2026-08-23 missing")
	}
	if goldenHasPrimary(ktm.Smarta, "2026-08-24") {
		t.Fatal("KTM 2026 Vanjuli day-2 must not be Smarta primary")
	}
	if !goldenHasPrimary(ktm.Smarta, "2026-06-25") {
		t.Fatal("KTM 2026 Pakshavardhini Nirjala Smarta 2026-06-25 missing")
	}
	if !goldenHasIskcon(ktm.Iskcon, "2026-06-26") {
		t.Fatal("KTM 2026 Nirjala ISKCON 2026-06-26 missing")
	}
}

func goldenHasPrimary(rows []ekadashiGoldenSmarta, date string) bool {
	for _, e := range rows {
		if e.Date == date && e.SmartaPrimary {
			return true
		}
	}
	return false
}

func goldenHasIskcon(rows []ekadashiGoldenIskcon, date string) bool {
	for _, e := range rows {
		if e.Date == date {
			return true
		}
	}
	return false
}
