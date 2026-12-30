package festival

import "strings"

func (c *Collection) matchAtKaala(r Rule, ctx DayContext, kaala string) (Match, bool) {
	sample := sampleForKaala(kaala, ctx)
	monthToday := monthOK(r.Timing, sample)
	if !monthToday && (!isPuurvaviddha(r.Timing.Priority) || !isSunriseKaala(kaala) ||
		strings.ToLower(r.Timing.AngaType) != "tithi" ||
		!kshayaTithiObservance(r.Timing.AngaNumber, sample, ctx.NextSunrise) ||
		!monthOK(r.Timing, ctx.NextSunrise)) {
		return Match{}, false
	}
	if !adhikaOK(r.Timing, sample) {
		return Match{}, false
	}
	ok, angaLabel := angaMatches(r.Timing, sample)
	kshaya := false
	sunriseFallback := false
	if !ok && isPuurvaviddha(r.Timing.Priority) && isSunriseKaala(kaala) &&
		strings.ToLower(r.Timing.AngaType) == "tithi" &&
		kshayaTithiObservance(r.Timing.AngaNumber, sample, ctx.NextSunrise) &&
		(monthToday || monthOK(r.Timing, ctx.NextSunrise)) {
		ok = true
		angaLabel = "tithi"
		kshaya = true
	}
	// Short daytime tithi: still observe if it prevailed at sunrise.
	if !ok && isPuurvaviddha(r.Timing.Priority) && isDaytimeKaala(kaala) &&
		monthOK(r.Timing, ctx.Sunrise) && adhikaOK(r.Timing, ctx.Sunrise) {
		if sunOK, sunLabel := angaMatches(r.Timing, ctx.Sunrise); sunOK {
			ok = true
			angaLabel = sunLabel
			sunriseFallback = true
		}
	}
	if !ok {
		return Match{}, false
	}
	// Puurvaviddha: vriddhi → first civil day only.
	if !kshaya && isPuurvaviddha(r.Timing.Priority) {
		prev := prevSampleForKaala(kaala, ctx)
		if prevHasTargetAnga(r.Timing, prev) {
			return Match{}, false
		}
		if sunriseFallback && prevHasTargetAnga(r.Timing, ctx.PrevSunrise) {
			return Match{}, false
		}
		if priorDayHigherKaalaHadTarget(r.Timing, ctx, kaala) {
			return Match{}, false
		}
	}
	// Uttaraviddha: vriddhi → last civil day only.
	if !kshaya && isUttaraviddha(r.Timing.Priority) {
		next := nextSampleForKaala(kaala, ctx)
		if nextHasTargetAnga(r.Timing, next) {
			return Match{}, false
		}
	}
	nameSample := sample
	if kshaya && !monthToday {
		nameSample = ctx.NextSunrise
	}
	return Match{
		ID:       r.ID,
		Name:     matchName(r, nameSample),
		Tags:     append([]string(nil), r.Tags...),
		Anga:     angaLabel,
		Priority: r.Timing.Priority,
	}, true
}

func prevHasTargetAnga(t Timing, prev DayAngas) bool {
	if prev.TithiNumber == 0 && prev.NakshatraNumber == 0 && prev.YogaNumber == 0 {
		return false
	}
	ok, _ := angaMatches(t, prev)
	return ok
}

func priorDayHigherKaalaHadTarget(t Timing, ctx DayContext, currentKaala string) bool {
	cur := normalizeKaala(currentKaala)
	for _, k := range t.KaalaChain() {
		if normalizeKaala(k) == cur {
			return false
		}
		if prevHasTargetAnga(t, prevSampleForKaala(k, ctx)) {
			return true
		}
	}
	return false
}

func nextHasTargetAnga(t Timing, next DayAngas) bool {
	if next.TithiNumber == 0 && next.NakshatraNumber == 0 && next.YogaNumber == 0 {
		return false
	}
	ok, _ := angaMatches(t, next)
	return ok
}

func kshayaTithiObservance(target int, today, next DayAngas) bool {
	if target < 1 || target > 30 || today.TithiNumber < 1 || next.TithiNumber < 1 {
		return false
	}
	pred := target - 1
	if pred < 1 {
		pred = 30
	}
	succ := target + 1
	if succ > 30 {
		succ = 1
	}
	return today.TithiNumber == pred && next.TithiNumber == succ
}
