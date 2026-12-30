package festival

import (
	"strings"

	"github.com/shrimlum/panchang/internal/janmashtami"
)

func (c *Collection) matchSmartaJanmashtami(r Rule, ctx DayContext) (Match, bool) {
	if strings.ToLower(r.Timing.AngaType) != "tithi" || r.Timing.AngaNumber != janmashtami.KrishnaAshtami {
		return Match{}, false
	}
	start := ctx.NishitaStart
	if start.TithiNumber == 0 && start.NakshatraNumber == 0 {
		start = sampleForKaala("निशीथः", ctx)
	}
	mid := ctx.Nishita
	if mid.TithiNumber == 0 && mid.NakshatraNumber == 0 {
		mid = start
	}
	tithi, nak := janmashtami.NishitaCover(start.TithiNumber, start.NakshatraNumber, mid.TithiNumber, mid.NakshatraNumber)
	sample := start
	sample.TithiNumber = tithi
	sample.NakshatraNumber = nak
	if sample.TithiNumber == 0 {
		sample = ctx.Sunrise
	}

	prevStart := ctx.PrevNishitaStart
	if prevStart.TithiNumber == 0 && prevStart.NakshatraNumber == 0 {
		prevStart = ctx.PrevNishita
	}
	prevMid := ctx.PrevNishita
	if prevMid.TithiNumber == 0 && prevMid.NakshatraNumber == 0 {
		prevMid = prevStart
	}
	prevT, prevN := janmashtami.NishitaCover(prevStart.TithiNumber, prevStart.NakshatraNumber, prevMid.TithiNumber, prevMid.NakshatraNumber)

	nextStart := ctx.NextNishitaStart
	if nextStart.TithiNumber == 0 && nextStart.NakshatraNumber == 0 {
		nextStart = ctx.NextNishita
	}
	nextMid := ctx.NextNishita
	if nextMid.TithiNumber == 0 && nextMid.NakshatraNumber == 0 {
		nextMid = nextStart
	}
	nextT, nextN := janmashtami.NishitaCover(nextStart.TithiNumber, nextStart.NakshatraNumber, nextMid.TithiNumber, nextMid.NakshatraNumber)

	if !monthOK(r.Timing, sample) || !adhikaOK(r.Timing, sample) {
		return Match{}, false
	}
	sunriseT := ctx.Sunrise.TithiNumber
	nextSunriseT := ctx.NextSunrise.TithiNumber
	observe := janmashtami.ObservesSmarta(tithi, nak, prevT, prevN, nextT, nextN)
	jayantiNext := janmashtami.JayantiYogaAt(
		ctx.NextSunrise.TithiNumber, ctx.NextSunrise.NakshatraNumber,
		ctx.NextMadhyahna.TithiNumber, ctx.NextMadhyahna.NakshatraNumber,
		ctx.NextAparahna.TithiNumber, ctx.NextAparahna.NakshatraNumber,
		ctx.NextAfterSunrise.TithiNumber, ctx.NextAfterSunrise.NakshatraNumber,
		ctx.NextAfterSunriseShort.TithiNumber, ctx.NextAfterSunriseShort.NakshatraNumber,
	)
	if observe && janmashtami.ShouldDeferBareAshtamiNishita(sunriseT, nextSunriseT, tithi, nak, nextT, nextN, jayantiNext) {
		observe = false
	}
	if !observe {
		jayantiToday := janmashtami.JayantiYogaAt(
			ctx.Sunrise.TithiNumber, ctx.Sunrise.NakshatraNumber,
			ctx.Madhyahna.TithiNumber, ctx.Madhyahna.NakshatraNumber,
			ctx.Aparahna.TithiNumber, ctx.Aparahna.NakshatraNumber,
			ctx.AfterSunrise.TithiNumber, ctx.AfterSunrise.NakshatraNumber,
			ctx.AfterSunriseShort.TithiNumber, ctx.AfterSunriseShort.NakshatraNumber,
		)
		observe = janmashtami.ObservesSmartaUdayaJoin(sunriseT, ctx.PrevSunrise.TithiNumber, prevT, prevN, tithi, nak, jayantiToday)
		if observe {
			sample = ctx.Sunrise
			sample.TithiNumber = sunriseT
		}
	}
	if !observe {
		return Match{}, false
	}
	return Match{
		ID:       r.ID,
		Name:     matchName(r, sample),
		Tags:     append([]string(nil), r.Tags...),
		Anga:     "tithi",
		Priority: r.Timing.Priority,
	}, true
}

func (c *Collection) matchVaishnavaJanmashtami(r Rule, ctx DayContext) (Match, bool) {
	if strings.ToLower(r.Timing.AngaType) != "tithi" || r.Timing.AngaNumber != janmashtami.KrishnaAshtami {
		return Match{}, false
	}
	sample := ctx.Sunrise
	if !monthOK(r.Timing, sample) || !adhikaOK(r.Timing, sample) {
		return Match{}, false
	}
	if !janmashtami.ObservesVaishnava(sample.TithiNumber) {
		return Match{}, false
	}
	// Vriddhi Ashtami: last sunrise day only.
	if ctx.NextSunrise.TithiNumber == janmashtami.KrishnaAshtami {
		return Match{}, false
	}
	return Match{
		ID:       r.ID,
		Name:     matchName(r, sample),
		Tags:     append([]string(nil), r.Tags...),
		Anga:     "tithi",
		Priority: r.Timing.Priority,
	}, true
}

func isJanmashtamiSmartaPriority(p string) bool {
	switch strings.ToLower(strings.TrimSpace(p)) {
	case "janmashtami_smarta", "smarta_janmashtami":
		return true
	default:
		return false
	}
}

func isJanmashtamiVaishnavaPriority(p string) bool {
	switch strings.ToLower(strings.TrimSpace(p)) {
	case "janmashtami_vaishnava", "vaishnava_janmashtami":
		return true
	default:
		return false
	}
}
