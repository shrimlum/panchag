//go:build cgo && swiss

package festival_test

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/festival"
)

func TestDrikEkadashiEngineMatchSwiss(t *testing.T) {
	if os.Getenv("EKADASHI_GOLDEN_MATCH") != "1" {
		t.Skip("set EKADASHI_GOLDEN_MATCH=1 to compare 2016–2028 Drik lists")
	}
	svc, ktm, chi := drikSwissSvc(t)
	g := loadEkadashiGoldens(t)
	locs := map[string]domain.Location{"kathmandu": ktm, "chicago": chi}

	from, to := 2016, 2028
	if s := os.Getenv("EKADASHI_GOLDEN_YEAR"); s != "" {
		y, err := strconv.Atoi(s)
		if err != nil {
			t.Fatal(err)
		}
		from, to = y, y
	}

	var missS, extraS, missV, extraV int
	var samples []string
	add := func(s string) {
		if len(samples) < 40 {
			samples = append(samples, s)
		}
	}
	for _, locName := range []string{"kathmandu", "chicago"} {
		loc := locs[locName]
		for y := from; y <= to; y++ {
			block := g.Years[locName][strconv.Itoa(y)]
			wantS := map[string]string{}
			wantV := map[string]string{}
			for _, e := range block.Smarta {
				if !e.SmartaPrimary {
					continue
				}
				wantS[e.Date] = smartaID(e.Paksha)
			}
			for _, e := range block.Iskcon {
				wantV[e.Date] = vaishnavaID(e.Paksha)
			}
			gotS, gotV := engineEkadashiYear(t, svc, loc, y)
			for date, id := range wantS {
				if gotS[date] != id {
					missS++
					add(fmt.Sprintf("%s %s smarta want %s got %s", locName, date, id, emptyDash(gotS[date])))
				}
			}
			for date, id := range gotS {
				if wantS[date] == "" {
					extraS++
					add(fmt.Sprintf("%s %s smarta extra %s", locName, date, id))
				}
			}
			for date, id := range wantV {
				if gotV[date] != id {
					missV++
					add(fmt.Sprintf("%s %s vaishnava want %s got %s", locName, date, id, emptyDash(gotV[date])))
				}
			}
			for date, id := range gotV {
				if wantV[date] == "" {
					extraV++
					add(fmt.Sprintf("%s %s vaishnava extra %s", locName, date, id))
				}
			}
		}
	}
	wantS := 0
	wantV := 0
	for _, locName := range []string{"kathmandu", "chicago"} {
		for y := from; y <= to; y++ {
			block := g.Years[locName][strconv.Itoa(y)]
			for _, e := range block.Smarta {
				if e.SmartaPrimary {
					wantS++
				}
			}
			wantV += len(block.Iskcon)
		}
	}
	t.Logf("smarta want=%d miss=%d extra=%d; vaishnava want=%d miss=%d extra=%d", wantS, missS, extraS, wantV, missV, extraV)
	for _, s := range samples {
		t.Log(s)
	}
	if missS+extraS+missV+extraV > 0 {
		t.Fatalf("not a 100%% Drik match; showing %d samples", len(samples))
	}
}

func engineEkadashiYear(t *testing.T, svc *festival.Service, loc domain.Location, year int) (smarta, vaishnava map[string]string) {
	t.Helper()
	smarta = map[string]string{}
	vaishnava = map[string]string{}
	for m := time.January; m <= time.December; m++ {
		res, err := svc.Month(context.Background(), festival.MonthRequest{
			Location: loc, Year: year, Month: m, Ayanamsa: ephemeris.AyanamsaLahiri,
		})
		if err != nil {
			t.Fatalf("%s %d-%02d: %v", loc.Timezone, year, m, err)
		}
		for _, d := range res.Days {
			for _, f := range d.Festivals {
				switch f.ID {
				case "ekadashi-shukla", "ekadashi-krishna":
					smarta[d.Date] = f.ID
				case "ekadashi-shukla-vaishnava", "ekadashi-krishna-vaishnava":
					vaishnava[d.Date] = f.ID
				}
			}
		}
	}
	return smarta, vaishnava
}

func smartaID(paksha string) string {
	if strings.EqualFold(paksha, "krishna") {
		return "ekadashi-krishna"
	}
	return "ekadashi-shukla"
}

func vaishnavaID(paksha string) string {
	return smartaID(paksha) + "-vaishnava"
}

func emptyDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
