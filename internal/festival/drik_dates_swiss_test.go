//go:build cgo && swiss

package festival_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/ephemeris/swe"
	"github.com/shrimlum/panchang/internal/festival"
	"github.com/shrimlum/panchang/internal/panchang"
)

// Pins major 2026 festivals to Drik Panchang for Kathmandu (geoname 1283240)
// and Chicago (geoname 4887398).
func TestDrikFestivalDates2026Swiss(t *testing.T) {
	svc, ktm, chi := drikSwissSvc(t)

	type pin struct {
		id   string
		y, m int
		d    int
	}
	has := func(loc domain.Location, p pin) bool {
		return drikHasFestival(t, svc, loc, p.id, p.y, p.m, p.d)
	}

	for _, p := range []pin{
		{"maha-shivaratri", 2026, 2, 15},
		{"akshaya-tritiya", 2026, 4, 19},
		{"ganesh-chaturthi", 2026, 9, 14},
		{"vijayadashami", 2026, 10, 20},
		{"diwali", 2026, 11, 8},
		{"tihar-laxmi-puja", 2026, 11, 8},
		{"mesha-sankranti", 2026, 4, 14},
		{"bishwakarma-puja", 2026, 9, 17},
	} {
		if !has(ktm, p) {
			t.Errorf("KTM missing %s on %04d-%02d-%02d", p.id, p.y, p.m, p.d)
		}
	}
	// Must not remain on prior Udaya-only civil days / wrong Madhyahna neighbors.
	for _, p := range []pin{
		{"maha-shivaratri", 2026, 2, 16},
		{"diwali", 2026, 11, 9},
		{"vijayadashami", 2026, 10, 21},
		{"ganesh-chaturthi", 2026, 9, 15},
		{"akshaya-tritiya", 2026, 4, 20},
	} {
		if has(ktm, p) {
			t.Errorf("KTM unexpected %s on %04d-%02d-%02d", p.id, p.y, p.m, p.d)
		}
	}

	for _, p := range []pin{
		{"maha-shivaratri", 2026, 2, 15},
		{"mesha-sankranti", 2026, 4, 13},
		{"bishwakarma-puja", 2026, 9, 16},
		{"diwali", 2026, 11, 8},
		{"vijayadashami", 2026, 10, 20},
		{"ganesh-chaturthi", 2026, 9, 14},
	} {
		if !has(chi, p) {
			t.Errorf("CHI missing %s on %04d-%02d-%02d", p.id, p.y, p.m, p.d)
		}
	}
	for _, p := range []pin{
		{"mesha-sankranti", 2026, 4, 14},
		{"bishwakarma-puja", 2026, 9, 17},
	} {
		if has(chi, p) {
			t.Errorf("CHI unexpected %s on %04d-%02d-%02d", p.id, p.y, p.m, p.d)
		}
	}

	// Multi-year criteria caught after 2024–2027 Drik sweep.
	for _, p := range []pin{
		{"holi-holika", 2024, 3, 24},
		{"diwali", 2024, 11, 1},
		{"basanta-panchami", 2025, 2, 2},
		{"diwali", 2025, 10, 21},
		{"ghatasthapana", 2027, 9, 30},
		{"holi-holika", 2027, 3, 21},
	} {
		if !has(ktm, p) {
			t.Errorf("KTM multi-year missing %s on %04d-%02d-%02d", p.id, p.y, p.m, p.d)
		}
	}
}

// TestDrikFestivalPins2017_2030Swiss loads Drik-agreed pins for Kathmandu and
// Chicago across 2017–2030 (historical + four years ahead from 2026). Generated
// from live API × Drik calendar sweeps; open mismatches are omitted until
// criteria settle.
func TestDrikFestivalPins2017_2030Swiss(t *testing.T) {
	svc, ktm, chi := drikSwissSvc(t)

	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	pinPath := filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", "testdata", "drik", "festival_pins_2017_2028.json"))
	raw, err := os.ReadFile(pinPath)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string][][]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}

	locs := map[string]domain.Location{"KTM": ktm, "CHI": chi}
	total := 0
	for city, rows := range decoded {
		loc, ok := locs[city]
		if !ok {
			t.Fatalf("unknown city %s", city)
		}
		for _, row := range rows {
			if len(row) != 4 {
				t.Fatalf("%s bad pin %+v", city, row)
			}
			id, _ := row[0].(string)
			y := int(row[1].(float64))
			m := int(row[2].(float64))
			d := int(row[3].(float64))
			total++
			if !drikHasFestival(t, svc, loc, id, y, m, d) {
				t.Errorf("%s missing %s on %04d-%02d-%02d", city, id, y, m, d)
			}
		}
	}
	if total < 300 {
		t.Fatalf("expected >=300 Drik pins through 2030, got %d", total)
	}
}

// Deprecated name kept as alias so older docs/CI invocations still run.
func TestDrikFestivalPins2017_2028Swiss(t *testing.T) {
	TestDrikFestivalPins2017_2030Swiss(t)
}

func drikSwissSvc(t *testing.T) (*festival.Service, domain.Location, domain.Location) {
	t.Helper()
	path := os.Getenv("SE_EPHE_PATH")
	if path == "" {
		t.Skip("SE_EPHE_PATH unset")
	}
	eph, err := swe.Open(path)
	if err != nil {
		t.Skip(err)
	}
	t.Cleanup(func() { eph.Close() })

	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", "data", "festivals"))
	col, err := festival.Load(festival.DefaultRulesPath(root))
	if err != nil {
		t.Fatal(err)
	}
	svc := &festival.Service{Rules: col, Panchang: &panchang.Service{Eph: eph}}
	ktm := domain.Location{Latitude: 27.7172, Longitude: 85.324, Timezone: "Asia/Kathmandu"}
	chi := domain.Location{Latitude: 41.8781, Longitude: -87.6298, Timezone: "America/Chicago"}
	return svc, ktm, chi
}

func drikHasFestival(t *testing.T, svc *festival.Service, loc domain.Location, id string, y, m, d int) bool {
	t.Helper()
	date := time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
	res, err := svc.Day(context.Background(), festival.DayRequest{
		Location: loc, Date: date, Ayanamsa: ephemeris.AyanamsaLahiri,
	})
	if err != nil {
		t.Fatalf("%s %v: %v", id, date, err)
	}
	for _, f := range res.Festivals {
		if f.ID == id {
			return true
		}
	}
	return false
}
