//go:build cgo && swiss

package panchang_test

import (
	"testing"

	"github.com/shrimlum/panchang/internal/muhurta"
	"github.com/shrimlum/panchang/internal/panchang"
)

func (c drikCase) checkMuhurtas(t *testing.T, res *panchang.DailyResult) {
	t.Helper()
	want := c.f.Expect
	// Sandhya: Smṛti ghaṭī (not Drik UI clocks) — covered by muhurta.TestClassicalSandhyaWindows.
	for _, w := range []struct{ name, start, end string }{
		{"Nishita", want.NishitaStartLocal, want.NishitaEndLocal},
		{"Brahma Muhurta", want.BrahmaStartLocal, want.BrahmaEndLocal},
		{"Abhijit", want.AbhijitStartLocal, want.AbhijitEndLocal},
		{"Vijaya Muhurta", want.VijayaStartLocal, want.VijayaEndLocal},
		{"Dur Muhurtam", want.DurMuhurtamStart, want.DurMuhurtamEnd},
		{"Rahu Kalam", want.RahuStartLocal, want.RahuEndLocal},
		{"Yamaganda", want.YamagandaStart, want.YamagandaEnd},
		{"Gulika", want.GulikaStartLocal, want.GulikaEndLocal},
		{"Godhuli Muhurta", want.GodhuliStartLocal, want.GodhuliEndLocal},
	} {
		c.checkMuhurta(t, res.Muhurtas, w.name, w.start, w.end)
	}
}

// checkMuhurta checks the first window called name against its pins.
func (c drikCase) checkMuhurta(t *testing.T, windows []muhurta.Window, name, start, end string) {
	t.Helper()
	if start == "" && end == "" {
		return
	}
	for _, w := range windows {
		if w.Name == name {
			c.checkClock(t, name+" start", w.Start, start, c.muhurtaTol())
			c.checkClock(t, name+" end", w.End, end, c.muhurtaTol())
			return
		}
	}
	t.Errorf("missing muhurta %q", name)
}

// checkYoga checks the first yoga window called name against its pins.
func (c drikCase) checkYoga(t *testing.T, yogas []muhurta.YogaWindow, name, start, end string) {
	t.Helper()
	if start == "" && end == "" {
		return
	}
	for _, y := range yogas {
		if y.Name == name {
			c.checkClock(t, name+" start", y.Start, start, c.yogaTol())
			c.checkClock(t, name+" end", y.End, end, c.yogaTol())
			return
		}
	}
	t.Errorf("missing timed yoga %q", name)
}

func (c drikCase) checkDayFlag(t *testing.T, res *panchang.DailyResult, name string, want *bool) {
	t.Helper()
	if want == nil {
		return
	}
	for _, fl := range res.DayFlags {
		if fl.Name == name {
			if fl.Active != *want {
				t.Errorf("%s got active=%v want %v", name, fl.Active, *want)
			}
			return
		}
	}
	t.Errorf("missing day flag %q, want active=%v", name, *want)
}

func (c drikCase) needsMuhurtaService() bool {
	want := c.f.Expect
	return want.ChogAmritStart != "" || want.Hora0Lord != "" ||
		want.PanchakaRahitaCount > 0 || want.UdayaLagnaMinCount > 0 ||
		want.GandaMoolStartLocal != ""
}

// checkChoghadiya checks the first daytime Amrit choghadiya.
func (c drikCase) checkChoghadiya(t *testing.T, res *muhurta.DailyResult) {
	t.Helper()
	start, end := c.f.Expect.ChogAmritStart, c.f.Expect.ChogAmritEnd
	if start == "" && end == "" {
		return
	}
	for _, ch := range res.Choghadiya {
		if ch.Daytime && ch.Kind == muhurta.ChoghadiyaAmrit {
			c.checkClock(t, "choghadiya amrit start", ch.Start, start, c.muhurtaTol())
			c.checkClock(t, "choghadiya amrit end", ch.End, end, c.muhurtaTol())
			return
		}
	}
	t.Errorf("missing daytime Amrit choghadiya")
}

func (c drikCase) checkHora(t *testing.T, res *muhurta.DailyResult) {
	t.Helper()
	want := c.f.Expect
	if want.Hora0Lord == "" || len(res.Hora) == 0 {
		return
	}
	first := res.Hora[0]
	if first.Lord != want.Hora0Lord {
		t.Errorf("hora0 lord got %q want %q", first.Lord, want.Hora0Lord)
	}
	c.checkClock(t, "hora0 start", first.Start, want.Hora0StartLocal, c.muhurtaTol())
	c.checkClock(t, "hora0 end", first.End, want.Hora0EndLocal, c.muhurtaTol())
}

func (c drikCase) checkLagnaCounts(t *testing.T, res *muhurta.DailyResult) {
	t.Helper()
	want := c.f.Expect
	if want.PanchakaRahitaCount > 0 && len(res.PanchakaRahita) != want.PanchakaRahitaCount {
		t.Errorf("panchaka_rahita count got %d want %d", len(res.PanchakaRahita), want.PanchakaRahitaCount)
	}
	if want.UdayaLagnaMinCount > 0 && len(res.UdayaLagna) < want.UdayaLagnaMinCount {
		t.Errorf("udaya_lagna count got %d want >=%d", len(res.UdayaLagna), want.UdayaLagnaMinCount)
	}
}
