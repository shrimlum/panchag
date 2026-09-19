package festival

import (
	"strings"
	"unicode"

	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/janmashtami"
	"github.com/shrimlum/panchang/internal/vaishnava"
)

// DayAngas is an anga snapshot at one sample instant.
type DayAngas struct {
	TithiNumber     int  // 1–30
	NakshatraNumber int  // 1–27
	YogaNumber      int  // 1–27
	LunarMonth      int  // 1–12, 0 = unknown / any
	SolarMonth      int  // 1–12 sidereal Sun sign, 0 = unknown
	WeekdayIndex    int  // 0=Sunday
	SankrantiInto   int  // 1–12 if this civil day observes that sankranti; 0 = none
	Adhika          bool // amanta adhika māsa
}

// DayContext is one civil day's inputs for festival matching.
type DayContext struct {
	Sunrise          DayAngas
	Nishita          DayAngas // midpoint of Nishita; Shivaratri / generic Nishita kaala
	NishitaStart     DayAngas // start of Nishita; Janmashtami Ashtami-vyapini
	Arunodaya        DayAngas // sunrise−96m; for Vaishnava Ekadashi (priority=vaishnava)
	Pradosh          DayAngas // shortly after sunset (Godhuli); Diwali / Lakshmi
	Madhyahna        DayAngas // midday (sunrise–sunset midpoint); Ganesh / Basanta / Rama Navami
	Aparahna         DayAngas // start of 4th fifth of daytime; Vijayadashami
	PrevSunrise      DayAngas // previous civil day's sunrise; enables puurvaviddha vriddhi handling
	PrevNishita      DayAngas
	PrevNishitaStart DayAngas
	PrevPradosh      DayAngas
	PrevMadhyahna    DayAngas
	PrevAparahna     DayAngas
	NextSunrise      DayAngas // next civil day's sunrise; enables puurvaviddha kshaya tithi observance
	NextNishita      DayAngas
	NextNishitaStart DayAngas
	NextPradosh      DayAngas // uttaraviddha for Pradosh (e.g. Diwali)
	NextMadhyahna    DayAngas
	NextAparahna     DayAngas
	PrevArunodaya    DayAngas // previous civil day's Arunodaya; Vaishnava Viddha/kshaya
	NextArunodaya    DayAngas // next civil day's Arunodaya; Vaishnava Athirikta last-day
	// UpcomingSunriseTithis is sunrise tithi numbers from this day forward (inclusive),
	// used for Paksha Vardhini Mahadwadashi (Purnima/Amavasya vriddhi). Filled by
	// MatchCalendar / Service when neighbors are available.
	UpcomingSunriseTithis []int
	// AnchorIDs are festival ids matched on this civil day after the primary pass
	// (filled by MatchCalendar / ApplyRelative).
	AnchorIDs map[string]bool
}

// Match is a festival assigned to a civil day.
type Match struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Tags     []string `json:"tags,omitempty"`
	Anga     string   `json:"matched_anga"`
	Priority string   `json:"priority"`
}

// MatchDay returns festivals whose timing matches this civil day (non-relative rules).
// Relative rules (anchor_festival_id set) are skipped; use MatchCalendar or
// MatchDayWithAnchors after resolving anchors from prior days.
//
// Kaala: सूर्योदयः / empty → sunrise angas; निशीथः / nishita → Nishita angas
// (falls back to sunrise if Nishita unset); अरुणोदयः / arunodaya → Arunodaya;
// प्रदोषः → Pradosh; मध्याह्नः → Madhyahna; अपराह्णः → Aparahna.
// Unknown kaala falls back to sunrise. Optional Timing.KaalaFallbacks are tried
// in order when the preferred kaala does not match (cookbook hierarchy).
//
// month_type lunar_month uses LunarMonth; solar_sidereal_month uses SolarMonth.
// month_number 0 matches any month. Adhika: nija_only rejects adhika days;
// adhika_only requires Adhika; empty / other → allow both.
//
// Priority puurvaviddha (default) with sunrise kaala: Udaya anga at sunrise is
// the civil day (Drik-class for curated rules). When PrevSunrise is set (e.g.
// MatchCalendar / month views) and the target anga repeats (vriddhi), only the
// first civil day matches. When NextSunrise is set and the target tithi is
// kshaya (sunrise jumps target−1 → target+1), the prior civil day observes
// (same pattern as electional Chaturmas Ekadashi). Single-day MatchDay is pure
// Udaya unless NextSunrise is supplied.
//
// Smarta Ekadashi stays Udaya + puurvaviddha. Drik/Hamro sometimes list a
// begin-day (Dashami sunrise + Ekadashi by Madhyahna) and Gauna the next Udaya
// day; KTM+CHI 2025–2027 showed that Madhyahna discriminator over-fires (~81%)
// with identical sky samples on true vs false begin cards, so it is not wired.
//
// Madhyahna / Aparahna: if the target tithi prevails at sunrise but ends before
// the daytime sample, puurvaviddha still observes that civil day (short tithi;
// Drik Basanta/Vijaya).
//
// Priority vaishnava (Ekadashi tithi 11/26): Madhva/Drik Arunodaya observance via
// internal/vaishnava — Athirikta last day only; Paksha Vardhini → Mahadwadashi
// (Dwadashi) when Purnima/Amavasya is vriddhi (ISKCON list); parallel IDs only.
func (c *Collection) MatchDay(day DayAngas) []Match {
	return c.MatchDayContext(DayContext{Sunrise: day, Nishita: day})
}

// MatchDayContext matches non-relative rules against sunrise/nishita samples.
func (c *Collection) MatchDayContext(ctx DayContext) []Match {
	if c == nil {
		return nil
	}
	var out []Match
	for _, r := range c.Rules {
		if r.Timing.AnchorFestivalID != "" {
			continue
		}
		if m, ok := c.matchIndependent(r, ctx); ok {
			out = append(out, m)
		}
	}
	return out
}

// MatchDayWithAnchors matches all rules, including relative ones whose anchor
// appears in priorAnchorIDs (ids matched on civil day − offset).
func (c *Collection) MatchDayWithAnchors(ctx DayContext, priorAnchorIDs map[string]bool) []Match {
	out := c.MatchDayContext(ctx)
	if c == nil {
		return out
	}
	seen := map[string]bool{}
	for _, m := range out {
		seen[m.ID] = true
	}
	for _, r := range c.Rules {
		if r.Timing.AnchorFestivalID == "" {
			continue
		}
		if !priorAnchorIDs[r.Timing.AnchorFestivalID] {
			continue
		}
		// Relative rules inherit civil-day placement; no anga re-check.
		if seen[r.ID] {
			continue
		}
		out = append(out, Match{
			ID:       r.ID,
			Name:     r.DisplayName(),
			Tags:     append([]string(nil), r.Tags...),
			Anga:     "relative",
			Priority: r.Timing.Priority,
		})
	}
	return out
}

// MatchCalendar runs a primary pass then relative offset pass over consecutive civil days.
// Fills PrevSunrise / NextSunrise / PrevArunodaya from neighbors when unset so
// puurvaviddha vriddhi/kshaya and Vaishnava Viddha work, unless the whole range
// looks like a static/frozen ephemeris (identical tithi every day).
func (c *Collection) MatchCalendar(days []DayContext) [][]Match {
	n := len(days)
	out := make([][]Match, n)
	ids := make([]map[string]bool, n)
	static := calendarLooksStatic(days)
	for i := range days {
		if !static && i > 0 && days[i].PrevSunrise.TithiNumber == 0 && days[i].PrevSunrise.NakshatraNumber == 0 {
			days[i].PrevSunrise = days[i-1].Sunrise
		}
		if !static && i > 0 && days[i].PrevNishita.TithiNumber == 0 && days[i].PrevNishita.NakshatraNumber == 0 {
			days[i].PrevNishita = days[i-1].Nishita
		}
		if !static && i > 0 && days[i].PrevNishitaStart.TithiNumber == 0 && days[i].PrevNishitaStart.NakshatraNumber == 0 {
			days[i].PrevNishitaStart = days[i-1].NishitaStart
		}
		if !static && i > 0 && days[i].PrevPradosh.TithiNumber == 0 && days[i].PrevPradosh.NakshatraNumber == 0 {
			days[i].PrevPradosh = days[i-1].Pradosh
		}
		if !static && i > 0 && days[i].PrevMadhyahna.TithiNumber == 0 && days[i].PrevMadhyahna.NakshatraNumber == 0 {
			days[i].PrevMadhyahna = days[i-1].Madhyahna
		}
		if !static && i > 0 && days[i].PrevAparahna.TithiNumber == 0 && days[i].PrevAparahna.NakshatraNumber == 0 {
			days[i].PrevAparahna = days[i-1].Aparahna
		}
		if !static && i+1 < n && days[i].NextSunrise.TithiNumber == 0 && days[i].NextSunrise.NakshatraNumber == 0 {
			days[i].NextSunrise = days[i+1].Sunrise
		}
		if !static && i+1 < n && days[i].NextNishita.TithiNumber == 0 && days[i].NextNishita.NakshatraNumber == 0 {
			days[i].NextNishita = days[i+1].Nishita
		}
		if !static && i+1 < n && days[i].NextNishitaStart.TithiNumber == 0 && days[i].NextNishitaStart.NakshatraNumber == 0 {
			days[i].NextNishitaStart = days[i+1].NishitaStart
		}
		if !static && i+1 < n && days[i].NextPradosh.TithiNumber == 0 && days[i].NextPradosh.NakshatraNumber == 0 {
			days[i].NextPradosh = days[i+1].Pradosh
		}
		if !static && i+1 < n && days[i].NextMadhyahna.TithiNumber == 0 && days[i].NextMadhyahna.NakshatraNumber == 0 {
			days[i].NextMadhyahna = days[i+1].Madhyahna
		}
		if !static && i+1 < n && days[i].NextAparahna.TithiNumber == 0 && days[i].NextAparahna.NakshatraNumber == 0 {
			days[i].NextAparahna = days[i+1].Aparahna
		}
		if !static && i > 0 && days[i].PrevArunodaya.TithiNumber == 0 && days[i].PrevArunodaya.NakshatraNumber == 0 {
			days[i].PrevArunodaya = days[i-1].Arunodaya
		}
		if !static && i+1 < n && days[i].NextArunodaya.TithiNumber == 0 && days[i].NextArunodaya.NakshatraNumber == 0 {
			days[i].NextArunodaya = days[i+1].Arunodaya
		}
		if !static && len(days[i].UpcomingSunriseTithis) == 0 {
			days[i].UpcomingSunriseTithis = upcomingSunriseTithis(days, i)
		}
		out[i] = c.MatchDayContext(days[i])
		ids[i] = map[string]bool{}
		for _, m := range out[i] {
			ids[i][m.ID] = true
		}
	}
	for i := range days {
		for _, r := range c.Rules {
			if r.Timing.AnchorFestivalID == "" {
				continue
			}
			off := r.Timing.Offset
			src := i - off
			if src < 0 || src >= n {
				continue
			}
			if !ids[src][r.Timing.AnchorFestivalID] {
				continue
			}
			if ids[i][r.ID] {
				continue
			}
			m := Match{
				ID:       r.ID,
				Name:     r.DisplayName(),
				Tags:     append([]string(nil), r.Tags...),
				Anga:     "relative",
				Priority: r.Timing.Priority,
			}
			out[i] = append(out[i], m)
			ids[i][r.ID] = true
		}
	}
	return out
}

func (c *Collection) matchIndependent(r Rule, ctx DayContext) (Match, bool) {
	if r.Timing.MonthType == "" && r.Timing.AngaType == "" {
		return Match{}, false // description_only
	}
	if isVaishnavaPriority(r.Timing.Priority) {
		return c.matchVaishnavaEkadashi(r, ctx)
	}
	if isJanmashtamiSmartaPriority(r.Timing.Priority) {
		return c.matchSmartaJanmashtami(r, ctx)
	}
	if isJanmashtamiVaishnavaPriority(r.Timing.Priority) {
		return c.matchVaishnavaJanmashtami(r, ctx)
	}
	// Preferred kaala first, then ordered kaala_fallbacks (cookbook hierarchy).
	for _, kaala := range r.Timing.KaalaChain() {
		if m, ok := c.matchAtKaala(r, ctx, kaala); ok {
			return m, true
		}
	}
	return Match{}, false
}

func (c *Collection) matchAtKaala(r Rule, ctx DayContext, kaala string) (Match, bool) {
	sample := sampleForKaala(kaala, ctx)
	monthToday := monthOK(r.Timing, sample)
	if !monthToday && !(isPuurvaviddha(r.Timing.Priority) && isSunriseKaala(kaala) &&
		strings.ToLower(r.Timing.AngaType) == "tithi" &&
		kshayaTithiObservance(r.Timing.AngaNumber, sample, ctx.NextSunrise) &&
		monthOK(r.Timing, ctx.NextSunrise)) {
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
	// Madhyahna/Aparahna: when the target tithi prevails at sunrise but ends before the
	// daytime sample (short tithi), Drik still assigns the festival to that civil day.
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
	// Puurvaviddha: on vriddhi, only the first civil day observes (per sample kaala).
	if !kshaya && isPuurvaviddha(r.Timing.Priority) {
		prev := prevSampleForKaala(kaala, ctx)
		if prevHasTargetAnga(r.Timing, prev) {
			return Match{}, false
		}
		// Sunrise fallback must also respect prior-day daytime (or sunrise) presence of
		// the target — otherwise Tritiya vriddhi fires on the second morning when
		// Madhyahna has already moved on (Akshaya/Ganesh 2026 regression).
		if sunriseFallback {
			if prevHasTargetAnga(r.Timing, ctx.PrevSunrise) {
				return Match{}, false
			}
		}
		// Prefer earlier kaalas in the chain on the previous day: Madhyahna Tritiya
		// day1 must not also fire Udaya Tritiya day2 (Akshaya KTM 2026).
		if priorDayHigherKaalaHadTarget(r.Timing, ctx, kaala) {
			return Match{}, false
		}
	}
	// Uttaraviddha: on vriddhi, only the last civil day observes (per sample kaala).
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

// matchSmartaJanmashtami: best Krishna Ashtami–Rohini combination at Nishita.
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
	if !janmashtami.ObservesSmarta(tithi, nak, prevT, prevN, nextT, nextN) {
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

// matchVaishnavaJanmashtami: Ashtami at sunrise — never a Saptami civil date.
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
	// Vriddhi Ashtami sunrises: prefer the later day (uttaraviddha) — matches Drik
	// ISKCON when Ashtami covers two mornings (e.g. KTM 2028).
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

func isVaishnavaPriority(p string) bool {
	switch strings.ToLower(strings.TrimSpace(p)) {
	case "vaishnava", "vaisnava":
		return true
	default:
		return false
	}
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

func isPuurvaviddha(p string) bool {
	switch strings.ToLower(strings.TrimSpace(p)) {
	case "", "puurvaviddha", "purvaviddha":
		return true
	default:
		return false
	}
}

func isUttaraviddha(p string) bool {
	switch strings.ToLower(strings.TrimSpace(p)) {
	case "uttaraviddha", "uttara", "paraviddha", "para":
		return true
	default:
		return false
	}
}

func isSunriseKaala(kaala string) bool {
	switch normalizeKaala(kaala) {
	case "", "suryodaya", "udaya", "सूर्योदयः", "सूर्योदय":
		return true
	case "nishita", "nishithah", "निशीथः", "निशीथ",
		"arunodaya", "अरुणोदयः", "अरुणोदय",
		"pradosha", "pradosh", "प्रदोषः", "प्रदोष",
		"madhyahna", "madhyahnaḥ", "मध्याह्नः", "मध्याह्न",
		"aparahna", "aparāhṇa", "अपराह्णः", "अपराह्ण":
		return false
	default:
		return true // unknown → sunrise
	}
}

// isDaytimeKaala is Madhyahna or Aparahna — samples that can miss a short morning tithi.
func isDaytimeKaala(kaala string) bool {
	switch normalizeKaala(kaala) {
	case "madhyahna", "madhyahnaḥ", "मध्याह्नः", "मध्याह्न",
		"aparahna", "aparāhṇa", "अपराह्णः", "अपराह्ण":
		return true
	default:
		return false
	}
}

func prevHasTargetAnga(t Timing, prev DayAngas) bool {
	if prev.TithiNumber == 0 && prev.NakshatraNumber == 0 && prev.YogaNumber == 0 {
		return false // unset
	}
	ok, _ := angaMatches(t, prev)
	return ok
}

// priorDayHigherKaalaHadTarget is true when a kaala preferred over currentKaala
// (earlier in KaalaChain) already carried the target on the previous civil day.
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

// kshayaTithiObservance is true when target tithi never prevails at sunrise:
// today is target−1 and the next sunrise is target+1 (wrap 1↔30).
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

// calendarLooksStatic is true when every sunrise tithi is identical (fake/frozen eph).
func calendarLooksStatic(days []DayContext) bool {
	if len(days) < 2 {
		return false
	}
	t0 := days[0].Sunrise.TithiNumber
	if t0 == 0 {
		return false
	}
	for _, d := range days[1:] {
		if d.Sunrise.TithiNumber != t0 {
			return false
		}
	}
	return true
}

// upcomingSunriseTithis returns sunrise tithi numbers from days[i] forward (inclusive).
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

func sampleForKaala(kaala string, ctx DayContext) DayAngas {
	switch normalizeKaala(kaala) {
	case "nishita", "nishithah", "निशीथः", "निशीथ":
		if ctx.Nishita.TithiNumber != 0 || ctx.Nishita.NakshatraNumber != 0 {
			return ctx.Nishita
		}
		return ctx.Sunrise
	case "arunodaya", "अरुणोदयः", "अरुणोदय":
		if ctx.Arunodaya.TithiNumber != 0 || ctx.Arunodaya.NakshatraNumber != 0 {
			return ctx.Arunodaya
		}
		return ctx.Sunrise
	case "pradosha", "pradosh", "प्रदोषः", "प्रदोष":
		if ctx.Pradosh.TithiNumber != 0 || ctx.Pradosh.NakshatraNumber != 0 {
			return ctx.Pradosh
		}
		return ctx.Sunrise
	case "madhyahna", "madhyahnaḥ", "मध्याह्नः", "मध्याह्न":
		if ctx.Madhyahna.TithiNumber != 0 || ctx.Madhyahna.NakshatraNumber != 0 {
			return ctx.Madhyahna
		}
		return ctx.Sunrise
	case "aparahna", "aparāhṇa", "अपराह्णः", "अपराह्ण":
		if ctx.Aparahna.TithiNumber != 0 || ctx.Aparahna.NakshatraNumber != 0 {
			return ctx.Aparahna
		}
		return ctx.Sunrise
	default:
		// सूर्योदयः, empty, unknown → sunrise
		return ctx.Sunrise
	}
}

func prevSampleForKaala(kaala string, ctx DayContext) DayAngas {
	switch normalizeKaala(kaala) {
	case "nishita", "nishithah", "निशीथः", "निशीथ":
		return ctx.PrevNishita
	case "pradosha", "pradosh", "प्रदोषः", "प्रदोष":
		return ctx.PrevPradosh
	case "madhyahna", "madhyahnaḥ", "मध्याह्नः", "मध्याह्न":
		return ctx.PrevMadhyahna
	case "aparahna", "aparāhṇa", "अपराह्णः", "अपराह्ण":
		return ctx.PrevAparahna
	default:
		return ctx.PrevSunrise
	}
}

func nextSampleForKaala(kaala string, ctx DayContext) DayAngas {
	switch normalizeKaala(kaala) {
	case "nishita", "nishithah", "निशीथः", "निशीथ":
		return ctx.NextNishita
	case "pradosha", "pradosh", "प्रदोषः", "प्रदोष":
		return ctx.NextPradosh
	case "madhyahna", "madhyahnaḥ", "मध्याह्नः", "मध्याह्न":
		return ctx.NextMadhyahna
	case "aparahna", "aparāhṇa", "अपराह्णः", "अपराह्ण":
		return ctx.NextAparahna
	default:
		return ctx.NextSunrise
	}
}

func normalizeKaala(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	// Strip combining marks lightly: keep Devanagari as-is for switch above.
	var b strings.Builder
	for _, r := range s {
		if unicode.IsSpace(r) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func monthOK(t Timing, day DayAngas) bool {
	if t.MonthNumber == 0 {
		return true
	}
	mt := strings.ToLower(t.MonthType)
	switch mt {
	case "", "lunar_month":
		if day.LunarMonth == 0 {
			return false
		}
		return t.MonthNumber == day.LunarMonth
	case "solar_sidereal_month":
		if day.SolarMonth == 0 {
			return false
		}
		return t.MonthNumber == day.SolarMonth
	default:
		return false
	}
}

func adhikaOK(t Timing, day DayAngas) bool {
	// Solar sankranti festivals are independent of lunar adhika māsa.
	if strings.EqualFold(t.AngaType, "sankranti") ||
		strings.EqualFold(t.MonthType, "solar_sidereal_month") {
		return true
	}
	switch strings.ToLower(strings.TrimSpace(t.AdhikaMaasaHandling)) {
	case "nija_only":
		return !day.Adhika
	case "adhika_only":
		return day.Adhika
	default:
		return true
	}
}

func angaMatches(t Timing, day DayAngas) (bool, string) {
	switch strings.ToLower(t.AngaType) {
	case "tithi":
		if day.TithiNumber == t.AngaNumber {
			return true, "tithi"
		}
	case "nakshatra":
		if day.NakshatraNumber == t.AngaNumber {
			return true, "nakshatra"
		}
	case "yoga":
		if day.YogaNumber == t.AngaNumber {
			return true, "yoga"
		}
	case "day":
		if day.WeekdayIndex+1 == t.AngaNumber {
			return true, "weekday"
		}
	case "sankranti":
		if day.SankrantiInto != 0 && day.SankrantiInto == t.AngaNumber {
			return true, "sankranti"
		}
	}
	return false, ""
}

// FromPanchangAngas builds DayAngas from anga package snapshots.
func FromPanchangAngas(t anga.Tithi, n anga.Nakshatra, y anga.Yoga, v anga.Vara, lunarMonth, solarMonth int) DayAngas {
	return DayAngas{
		TithiNumber:     t.Number,
		NakshatraNumber: n.Number,
		YogaNumber:      y.Number,
		LunarMonth:      lunarMonth,
		SolarMonth:      solarMonth,
		WeekdayIndex:    v.Index,
	}
}

// FromPanchang builds DayAngas including adhika from a lunar month snapshot.
func FromPanchang(t anga.Tithi, n anga.Nakshatra, y anga.Yoga, v anga.Vara, lunar anga.LunarMonth, solarMonth int) DayAngas {
	d := FromPanchangAngas(t, n, y, v, lunar.Number, solarMonth)
	d.Adhika = lunar.Adhika
	return d
}

// SolarMonthFromSun returns sidereal Sun sign number 1–12.
func SolarMonthFromSun(sunLon float64) int {
	n, _ := anga.SignFromLongitude(sunLon)
	return n
}
