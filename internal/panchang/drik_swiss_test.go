//go:build cgo && swiss

package panchang_test

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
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
		f := f
		t.Run(f.ID, func(t *testing.T) {
			date, _ := time.Parse("2006-01-02", f.Date)
			aya, err := ephemeris.ParseAyanamsa(f.Ayanamsa)
			if err != nil {
				t.Fatal(err)
			}
			loc := domain.Location{
				Latitude: f.Location.Lat, Longitude: f.Location.Lon,
				Altitude: f.Location.Alt, Timezone: f.Location.Tz,
			}
			res, err := svc.Daily(context.Background(), panchang.DailyRequest{
				Location: loc, Date: date, Ayanamsa: aya,
			})
			if err != nil {
				t.Fatal(err)
			}
			srTol := time.Duration(f.Tolerances.SunriseSeconds) * time.Second
			if srTol == 0 {
				srTol = 120 * time.Second
			}
			ssTol := time.Duration(f.Tolerances.SunsetSeconds) * time.Second
			if ssTol == 0 {
				ssTol = 120 * time.Second
			}
			if f.Expect.SunriseLocal != "" {
				if d := localClockDiff(t, res.Sunrise, f.Location.Tz, f.Expect.SunriseLocal); d > srTol {
					t.Errorf("sunrise delta %v > %v (got %v local)", d, srTol, res.Sunrise.In(mustLoc(t, f.Location.Tz)))
				}
			}
			if f.Expect.SunsetLocal != "" {
				if d := localClockDiff(t, res.Sunset, f.Location.Tz, f.Expect.SunsetLocal); d > ssTol {
					t.Errorf("sunset delta %v > %v", d, ssTol)
				}
			}
			slack := f.Tolerances.AngaNumberSlack
			if f.Expect.TithiNumber > 0 && absInt(res.Tithi.Number-f.Expect.TithiNumber) > slack {
				t.Errorf("tithi got %d want %d", res.Tithi.Number, f.Expect.TithiNumber)
			}
			if f.Expect.NakshatraNumber > 0 && absInt(res.Nakshatra.Number-f.Expect.NakshatraNumber) > slack {
				t.Errorf("nakshatra got %d want %d", res.Nakshatra.Number, f.Expect.NakshatraNumber)
			}
			if f.Expect.YogaNumber > 0 && absInt(res.Yoga.Number-f.Expect.YogaNumber) > slack {
				t.Errorf("yoga got %d want %d", res.Yoga.Number, f.Expect.YogaNumber)
			}
			if f.Expect.VaraEnglish != "" && res.Vara.English != f.Expect.VaraEnglish {
				t.Errorf("vara got %q want %q", res.Vara.English, f.Expect.VaraEnglish)
			}
			if f.Expect.KaranaName != "" && res.Karana.Name != f.Expect.KaranaName {
				t.Errorf("karana got %q want %q", res.Karana.Name, f.Expect.KaranaName)
			}
			if f.Expect.LunarMonthNumber > 0 && res.LunarMonth.Number != f.Expect.LunarMonthNumber {
				t.Errorf("lunar_month got %d want %d", res.LunarMonth.Number, f.Expect.LunarMonthNumber)
			}
			if f.Expect.LunarMonthName != "" && res.LunarMonth.Name != f.Expect.LunarMonthName {
				t.Errorf("lunar_month name got %q want %q", res.LunarMonth.Name, f.Expect.LunarMonthName)
			}
			if f.Expect.PurnimantaNumber > 0 && res.LunarMonth.PurnimantaNumber != f.Expect.PurnimantaNumber {
				t.Errorf("purnimanta got %d want %d", res.LunarMonth.PurnimantaNumber, f.Expect.PurnimantaNumber)
			}
			if f.Expect.PurnimantaName != "" && res.LunarMonth.PurnimantaName != f.Expect.PurnimantaName {
				t.Errorf("purnimanta name got %q want %q", res.LunarMonth.PurnimantaName, f.Expect.PurnimantaName)
			}
			if f.Expect.Adhika != nil && res.LunarMonth.Adhika != *f.Expect.Adhika {
				t.Errorf("adhika got %v want %v", res.LunarMonth.Adhika, *f.Expect.Adhika)
			}
			if f.Expect.SolarMonthNumber > 0 && res.SolarMonth.Number != f.Expect.SolarMonthNumber {
				t.Errorf("solar_month got %d want %d", res.SolarMonth.Number, f.Expect.SolarMonthNumber)
			}
			if f.Expect.SolarMonthDay > 0 && res.SolarMonth.Day != f.Expect.SolarMonthDay {
				t.Errorf("solar_month.day got %d want %d", res.SolarMonth.Day, f.Expect.SolarMonthDay)
			}
			if f.Expect.IsSankrantiDay != nil && res.SolarMonth.IsSankrantiDay != *f.Expect.IsSankrantiDay {
				t.Errorf("is_sankranti_day got %v want %v", res.SolarMonth.IsSankrantiDay, *f.Expect.IsSankrantiDay)
			}
			endTol := time.Duration(f.Tolerances.AngaEndSeconds) * time.Second
			if endTol == 0 {
				endTol = 120 * time.Second
			}
			if f.Expect.TithiEndsLocal != "" {
				if res.Tithi.EndsAt == nil {
					t.Errorf("missing tithi ends_at")
				} else if d := localClockDiff(t, *res.Tithi.EndsAt, f.Location.Tz, f.Expect.TithiEndsLocal); d > endTol {
					t.Errorf("tithi ends_at delta %v > %v", d, endTol)
				}
			}
			if f.Expect.NakshatraEndsLocal != "" {
				if res.Nakshatra.EndsAt == nil {
					t.Errorf("missing nakshatra ends_at")
				} else if d := localClockDiff(t, *res.Nakshatra.EndsAt, f.Location.Tz, f.Expect.NakshatraEndsLocal); d > endTol {
					t.Errorf("nakshatra ends_at delta %v > %v", d, endTol)
				}
			}
			if f.Expect.YogaEndsLocal != "" {
				if res.Yoga.EndsAt == nil {
					t.Errorf("missing yoga ends_at")
				} else if d := localClockDiff(t, *res.Yoga.EndsAt, f.Location.Tz, f.Expect.YogaEndsLocal); d > endTol {
					t.Errorf("yoga ends_at delta %v > %v", d, endTol)
				}
			}
			if f.Expect.MoonriseLocal != "" {
				if res.Moonrise == nil {
					t.Errorf("missing moonrise")
				} else {
					mrTol := time.Duration(f.Tolerances.MoonriseSeconds) * time.Second
					if mrTol == 0 {
						mrTol = 300 * time.Second
					}
					if d := localClockDiff(t, *res.Moonrise, f.Location.Tz, f.Expect.MoonriseLocal); d > mrTol {
						t.Errorf("moonrise delta %v > %v", d, mrTol)
					}
				}
			}
			if f.Expect.MoonsetLocal != "" {
				if res.Moonset == nil {
					t.Errorf("missing moonset")
				} else {
					msTol := time.Duration(f.Tolerances.MoonsetSeconds) * time.Second
					if msTol == 0 {
						msTol = 300 * time.Second
					}
					if d := localClockDiff(t, *res.Moonset, f.Location.Tz, f.Expect.MoonsetLocal); d > msTol {
						t.Errorf("moonset delta %v > %v", d, msTol)
					}
				}
			}
			nishTol := time.Duration(f.Tolerances.NishitaSeconds) * time.Second
			if nishTol == 0 {
				nishTol = 120 * time.Second
			}
			muhTol := time.Duration(f.Tolerances.MuhurtaSeconds) * time.Second
			if muhTol == 0 {
				muhTol = nishTol
			}
			yogaTol := time.Duration(f.Tolerances.YogaSeconds) * time.Second
			if yogaTol == 0 {
				yogaTol = muhTol
			}
			assertMuhurtaClock := func(name, startWant, endWant string) {
				if startWant == "" && endWant == "" {
					return
				}
				var w *struct{ Start, End time.Time }
				for i := range res.Muhurtas {
					if res.Muhurtas[i].Name == name {
						w = &struct{ Start, End time.Time }{res.Muhurtas[i].Start, res.Muhurtas[i].End}
						break
					}
				}
				if w == nil {
					t.Errorf("missing muhurta %q", name)
					return
				}
				if startWant != "" {
					if d := localClockDiff(t, w.Start, f.Location.Tz, startWant); d > muhTol {
						t.Errorf("%s start delta %v > %v (got %v)", name, d, muhTol, w.Start.In(mustLoc(t, f.Location.Tz)))
					}
				}
				if endWant != "" {
					if d := localClockDiff(t, w.End, f.Location.Tz, endWant); d > muhTol {
						t.Errorf("%s end delta %v > %v", name, d, muhTol)
					}
				}
			}
			assertMuhurtaClock("Nishita", f.Expect.NishitaStartLocal, f.Expect.NishitaEndLocal)
			assertMuhurtaClock("Brahma Muhurta", f.Expect.BrahmaStartLocal, f.Expect.BrahmaEndLocal)
			assertMuhurtaClock("Abhijit", f.Expect.AbhijitStartLocal, f.Expect.AbhijitEndLocal)
			assertMuhurtaClock("Vijaya Muhurta", f.Expect.VijayaStartLocal, f.Expect.VijayaEndLocal)
			assertMuhurtaClock("Dur Muhurtam", f.Expect.DurMuhurtamStart, f.Expect.DurMuhurtamEnd)
			assertMuhurtaClock("Rahu Kalam", f.Expect.RahuStartLocal, f.Expect.RahuEndLocal)
			assertMuhurtaClock("Yamaganda", f.Expect.YamagandaStart, f.Expect.YamagandaEnd)
			assertMuhurtaClock("Gulika", f.Expect.GulikaStartLocal, f.Expect.GulikaEndLocal)
			assertMuhurtaClock("Godhuli Muhurta", f.Expect.GodhuliStartLocal, f.Expect.GodhuliEndLocal)
			assertMuhurtaClock("Pratah Sandhya", f.Expect.PratahStartLocal, f.Expect.PratahEndLocal)
			assertMuhurtaClock("Sayahna Sandhya", f.Expect.SayahnaStartLocal, f.Expect.SayahnaEndLocal)

			needMuhurtaSvc := f.Expect.ChogAmritStart != "" || f.Expect.Hora0Lord != "" ||
				f.Expect.PanchakaRahitaCount > 0 || f.Expect.UdayaLagnaMinCount > 0 ||
				f.Expect.GandaMoolStartLocal != ""
			var muhRes *muhurta.DailyResult
			if needMuhurtaSvc {
				var err error
				muhRes, err = muhSvc.Daily(context.Background(), muhurta.DailyRequest{
					Location: loc, Date: date, Ayanamsa: aya,
				})
				if err != nil {
					t.Fatal(err)
				}
			}
			if muhRes != nil {
				if f.Expect.ChogAmritStart != "" || f.Expect.ChogAmritEnd != "" {
					var hit bool
					for _, c := range muhRes.Choghadiya {
						if c.Daytime && c.Kind == muhurta.ChoghadiyaAmrit {
							if f.Expect.ChogAmritStart != "" {
								if d := localClockDiff(t, c.Start, f.Location.Tz, f.Expect.ChogAmritStart); d > muhTol {
									t.Errorf("choghadiya amrit start delta %v", d)
								}
							}
							if f.Expect.ChogAmritEnd != "" {
								if d := localClockDiff(t, c.End, f.Location.Tz, f.Expect.ChogAmritEnd); d > muhTol {
									t.Errorf("choghadiya amrit end delta %v", d)
								}
							}
							hit = true
							break
						}
					}
					if !hit {
						t.Errorf("missing daytime Amrit choghadiya")
					}
				}
				if f.Expect.Hora0Lord != "" && len(muhRes.Hora) > 0 {
					if muhRes.Hora[0].Lord != f.Expect.Hora0Lord {
						t.Errorf("hora0 lord got %q want %q", muhRes.Hora[0].Lord, f.Expect.Hora0Lord)
					}
					if f.Expect.Hora0StartLocal != "" {
						if d := localClockDiff(t, muhRes.Hora[0].Start, f.Location.Tz, f.Expect.Hora0StartLocal); d > muhTol {
							t.Errorf("hora0 start delta %v", d)
						}
					}
					if f.Expect.Hora0EndLocal != "" {
						if d := localClockDiff(t, muhRes.Hora[0].End, f.Location.Tz, f.Expect.Hora0EndLocal); d > muhTol {
							t.Errorf("hora0 end delta %v", d)
						}
					}
				}
				if f.Expect.PanchakaRahitaCount > 0 && len(muhRes.PanchakaRahita) != f.Expect.PanchakaRahitaCount {
					t.Errorf("panchaka_rahita count got %d want %d", len(muhRes.PanchakaRahita), f.Expect.PanchakaRahitaCount)
				}
				if f.Expect.UdayaLagnaMinCount > 0 && len(muhRes.UdayaLagna) < f.Expect.UdayaLagnaMinCount {
					t.Errorf("udaya_lagna count got %d want >=%d", len(muhRes.UdayaLagna), f.Expect.UdayaLagnaMinCount)
				}
				if f.Expect.GandaMoolStartLocal != "" || f.Expect.GandaMoolEndLocal != "" {
					var y *struct{ Start, End time.Time }
					for i := range muhRes.Yogas {
						if muhRes.Yogas[i].Name == "Ganda Mool" {
							y = &struct{ Start, End time.Time }{muhRes.Yogas[i].Start, muhRes.Yogas[i].End}
							break
						}
					}
					if y == nil {
						t.Errorf("missing timed Ganda Mool")
					} else {
						if f.Expect.GandaMoolStartLocal != "" {
							if d := localClockDiff(t, y.Start, f.Location.Tz, f.Expect.GandaMoolStartLocal); d > yogaTol {
								t.Errorf("ganda mool start delta %v", d)
							}
						}
						if f.Expect.GandaMoolEndLocal != "" {
							if d := localClockDiff(t, y.End, f.Location.Tz, f.Expect.GandaMoolEndLocal); d > yogaTol {
								t.Errorf("ganda mool end delta %v", d)
							}
						}
					}
				}
			}

			if f.Expect.SarvarthaStart != "" || f.Expect.SarvarthaEnd != "" {
				var y *struct{ Start, End time.Time }
				for i := range res.Yogas {
					if res.Yogas[i].Name == "Sarvartha Siddhi Yoga" {
						y = &struct{ Start, End time.Time }{res.Yogas[i].Start, res.Yogas[i].End}
						break
					}
				}
				if y == nil {
					t.Errorf("missing Sarvartha Siddhi Yoga")
				} else {
					if f.Expect.SarvarthaStart != "" {
						if d := localClockDiff(t, y.Start, f.Location.Tz, f.Expect.SarvarthaStart); d > yogaTol {
							t.Errorf("sarvartha start delta %v > %v", d, yogaTol)
						}
					}
					if f.Expect.SarvarthaEnd != "" {
						if d := localClockDiff(t, y.End, f.Location.Tz, f.Expect.SarvarthaEnd); d > yogaTol {
							t.Errorf("sarvartha end delta %v > %v", d, yogaTol)
						}
					}
				}
			}
			if f.Expect.AmritKalamStart != "" || f.Expect.AmritKalamEnd != "" {
				var y *struct{ Start, End time.Time }
				for i := range res.Yogas {
					if res.Yogas[i].Name == "Amrit Kalam" {
						y = &struct{ Start, End time.Time }{res.Yogas[i].Start, res.Yogas[i].End}
						break
					}
				}
				if y == nil {
					t.Errorf("missing Amrit Kalam")
				} else {
					if f.Expect.AmritKalamStart != "" {
						if d := localClockDiff(t, y.Start, f.Location.Tz, f.Expect.AmritKalamStart); d > yogaTol {
							t.Errorf("amrit kalam start delta %v > %v (got %v)", d, yogaTol, y.Start.In(mustLoc(t, f.Location.Tz)))
						}
					}
					if f.Expect.AmritKalamEnd != "" {
						if d := localClockDiff(t, y.End, f.Location.Tz, f.Expect.AmritKalamEnd); d > yogaTol {
							t.Errorf("amrit kalam end delta %v > %v", d, yogaTol)
						}
					}
				}
			}
			if f.Expect.Panchak != nil || f.Expect.GandaMool != nil || f.Expect.Vinchudo != nil {
				gotFlag := func(name string) (bool, bool) {
					for _, fl := range res.DayFlags {
						if fl.Name == name {
							return fl.Active, true
						}
					}
					return false, false
				}
				if f.Expect.Panchak != nil {
					if active, ok := gotFlag("Panchak"); !ok || active != *f.Expect.Panchak {
						t.Errorf("panchak got active=%v want %v", active, *f.Expect.Panchak)
					}
				}
				if f.Expect.GandaMool != nil {
					if active, ok := gotFlag("Ganda Mool"); !ok || active != *f.Expect.GandaMool {
						t.Errorf("ganda mool got active=%v want %v", active, *f.Expect.GandaMool)
					}
				}
				if f.Expect.Vinchudo != nil {
					if active, ok := gotFlag("Vinchudo"); !ok || active != *f.Expect.Vinchudo {
						t.Errorf("vinchudo got active=%v want %v", active, *f.Expect.Vinchudo)
					}
				}
			}
			if len(f.Expect.Festivals) > 0 {
				fres, err := festSvc.Day(context.Background(), festival.DayRequest{
					Location: loc, Date: date, Ayanamsa: aya,
				})
				if err != nil {
					t.Fatal(err)
				}
				got := map[string]bool{}
				for _, m := range fres.Festivals {
					got[m.ID] = true
				}
				for _, id := range f.Expect.Festivals {
					if !got[id] {
						t.Errorf("missing festival %q in %+v", id, fres.Festivals)
					}
				}
			}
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
