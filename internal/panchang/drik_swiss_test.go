//go:build cgo && swiss

package panchang_test

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/ephemeris/swe"
	"github.com/shrimlum/panchang/internal/festival"
	"github.com/shrimlum/panchang/internal/muhurta"
	"github.com/shrimlum/panchang/internal/panchang"
)

// TestDrikGoldenSwiss compares live SE output to pinned Drik fixtures.
// Requires: ./scripts/setup-swisseph.sh and SE_EPHE_PATH.
func TestDrikGoldenSwiss(t *testing.T) {
	path := os.Getenv("SE_EPHE_PATH")
	if path == "" {
		t.Skip("SE_EPHE_PATH unset")
	}
	eph, err := swe.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer eph.Close()
	svc := &panchang.Service{Eph: eph}
	muhSvc := &muhurta.Service{Eph: eph}
	festCol := loadFestivalCatalog(t)
	festSvc := &festival.Service{Rules: festCol, Panchang: svc}

	for _, f := range loadDrikFixtures(t) {
		t.Run(f.ID, func(t *testing.T) {
			c := newDrikCase(t, f)
			res, err := svc.Daily(context.Background(), panchang.DailyRequest{
				Location: c.loc, Date: c.date, Ayanamsa: c.aya,
			})
			if err != nil {
				t.Fatal(err)
			}
			c.checkSun(t, res)
			c.checkAngas(t, res)
			c.checkMonths(t, res)
			c.checkAngaEnds(t, res)
			c.checkMoon(t, res)
			c.checkMuhurtas(t, res)
			if c.needsMuhurtaService() {
				muhRes, err := muhSvc.Daily(context.Background(), muhurta.DailyRequest{
					Location: c.loc, Date: c.date, Ayanamsa: c.aya,
				})
				if err != nil {
					t.Fatal(err)
				}
				c.checkChoghadiya(t, muhRes)
				c.checkHora(t, muhRes)
				c.checkLagnaCounts(t, muhRes)
				c.checkYoga(t, muhRes.Yogas, "Ganda Mool", f.Expect.GandaMoolStartLocal, f.Expect.GandaMoolEndLocal)
			}
			c.checkYoga(t, res.Yogas, "Sarvartha Siddhi Yoga", f.Expect.SarvarthaStart, f.Expect.SarvarthaEnd)
			c.checkYoga(t, res.Yogas, "Amrit Kalam", f.Expect.AmritKalamStart, f.Expect.AmritKalamEnd)
			c.checkDayFlag(t, res, "Panchak", f.Expect.Panchak)
			c.checkDayFlag(t, res, "Ganda Mool", f.Expect.GandaMool)
			c.checkDayFlag(t, res, "Vinchudo", f.Expect.Vinchudo)
			c.checkFestivals(t, festSvc)
		})
	}
}

func loadFestivalCatalog(t *testing.T) *festival.Collection {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", "data", "festivals"))
	col, err := festival.Load(festival.DefaultRulesPath(root))
	if err != nil {
		t.Fatal(err)
	}
	return col
}

func mustLoc(t *testing.T, tz string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(tz)
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
