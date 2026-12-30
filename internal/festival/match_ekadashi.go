package festival

import (
	"strings"

	"github.com/shrimlum/panchang/internal/ekadashi"
	"github.com/shrimlum/panchang/internal/vaishnava"
)

func isSmartaEkadashiRule(r Rule) bool {
	if strings.ToLower(r.Timing.AngaType) != "tithi" {
		return false
	}
	n := r.Timing.AngaNumber
	if n != ekadashi.ShuklaEkadashi && n != ekadashi.KrishnaEkadashi {
		return false
	}
	if !isPuurvaviddha(r.Timing.Priority) {
		return false
	}
	for _, kaala := range r.Timing.KaalaChain() {
		return isSunriseKaala(kaala)
	}
	return true
}

func (c *Collection) matchSmartaEkadashi(r Rule, ctx DayContext) (Match, bool) {
	target := r.Timing.AngaNumber
	if !ekadashi.ObservesSmarta(target, ekadashi.ObserveIn{
		Sunrise:     ctx.Sunrise.TithiNumber,
		NextSunrise: ctx.NextSunrise.TithiNumber,
		PrevSunrise: ctx.PrevSunrise.TithiNumber,
		Alpa:        ctx.AfterSunrise.TithiNumber,
		NextAlpa:    ctx.NextAfterSunrise.TithiNumber,
		PrevAlpa:    ctx.PrevAfterSunrise.TithiNumber,
		Short:       ctx.AfterSunriseShort.TithiNumber,
		NextShort:   ctx.NextAfterSunriseShort.TithiNumber,
	}) {
		return Match{}, false
	}
	sample := ctx.Sunrise
	if sample.TithiNumber == 0 {
		sample = ctx.NextSunrise
	}
	if !monthOK(r.Timing, sample) {
		return Match{}, false
	}
	if !adhikaOK(r.Timing, sample) {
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

func (c *Collection) matchVaishnavaEkadashi(r Rule, ctx DayContext) (Match, bool) {
	if strings.ToLower(r.Timing.AngaType) != "tithi" {
		return Match{}, false
	}
	target := r.Timing.AngaNumber
	if target != vaishnava.ShuklaEkadashi && target != vaishnava.KrishnaEkadashi {
		return Match{}, false
	}
	sample := sampleForKaala(r.Timing.Kaala, ctx)
	if sample.TithiNumber == 0 && (ctx.Arunodaya.TithiNumber != 0 || ctx.Arunodaya.NakshatraNumber != 0) {
		sample = ctx.Arunodaya
	}
	if sample.TithiNumber == 0 {
		sample = ctx.Sunrise
	}
	if !monthOK(r.Timing, sample) {
		return Match{}, false
	}
	if !adhikaOK(r.Timing, sample) {
		return Match{}, false
	}
	shukla := target == vaishnava.ShuklaEkadashi
	pv := false
	if len(ctx.UpcomingSunriseTithis) > 0 {
		pv = vaishnava.PakshaVardhini(shukla, ctx.UpcomingSunriseTithis)
	}
	if !vaishnava.ObservesEkadashi(target, ctx.PrevArunodaya.TithiNumber, ctx.Arunodaya.TithiNumber, ctx.NextArunodaya.TithiNumber, pv) {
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

func upcomingSunriseTithis(days []DayContext, i int) []int {
	if i < 0 || i >= len(days) {
		return nil
	}
	out := make([]int, 0, 10)
	for j := i; j < len(days) && j < i+10; j++ {
		t := days[j].Sunrise.TithiNumber
		if t == 0 {
			break
		}
		out = append(out, t)
	}
	return out
}
