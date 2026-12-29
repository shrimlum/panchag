package festival

import (
	"strings"
	"unicode"

	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/ekadashi"
	"github.com/shrimlum/panchang/internal/janmashtami"
	"github.com/shrimlum/panchang/internal/vaishnava"
)

// DayAngas is an anga snapshot at one sample instant.
type DayAngas struct {
	TithiNumber     int  // 1–30
	NakshatraNumber int  // 1–27
	YogaNumber      int  // 1–27
	LunarMonth      int  // 1–12, 0 = unknown
	SolarMonth      int  // 1–12 sidereal Sun sign, 0 = unknown
	WeekdayIndex    int  // 0=Sunday
	SankrantiInto   int  // 1–12 if this day observes that sankranti
	Adhika          bool // amanta adhika māsa
}

// DayContext is one civil day's inputs for festival matching.
type DayContext struct {
	Sunrise               DayAngas
	Nishita               DayAngas // Nishita midpoint
	NishitaStart          DayAngas // Nishita start (Janmashtami vyapini)
	Arunodaya             DayAngas // sunrise−96m (Vaishnava Ekadashi)
	Pradosh               DayAngas // after sunset (Diwali / Lakshmi)
	Madhyahna             DayAngas // midday
	Aparahna              DayAngas // 4th fifth of daytime
	AfterSunrise          DayAngas // sunrise + ekadashi.AlpaWindow (96m)
	AfterSunriseShort     DayAngas // sunrise + ekadashi.AlpaShortWindow (48m)
	PrevSunrise           DayAngas
	PrevNishita           DayAngas
	PrevNishitaStart      DayAngas
	PrevPradosh           DayAngas
	PrevMadhyahna         DayAngas
	PrevAparahna          DayAngas
	PrevAfterSunrise      DayAngas
	PrevAfterSunriseShort DayAngas
	NextSunrise           DayAngas
	NextNishita           DayAngas
	NextNishitaStart      DayAngas
	NextPradosh           DayAngas
	NextMadhyahna         DayAngas
	NextAparahna          DayAngas
	NextAfterSunrise      DayAngas
	NextAfterSunriseShort DayAngas
	PrevArunodaya         DayAngas
	NextArunodaya         DayAngas
	UpcomingSunriseTithis []int // today→ahead; MatchCalendar/Service
	AnchorIDs             map[string]bool
	// HolikaObserves is set by Service when Holika Dahan muhurta falls on this civil day.
	HolikaObserves bool
	HolikaReason   string // holika.Reason* when HolikaObserves
}

// Match is a festival assigned to a civil day.
type Match struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Tags     []string `json:"tags,omitempty"`
	Anga     string   `json:"matched_anga"`
	Priority string   `json:"priority"`
}

// MatchDay matches non-relative rules at sunrise only (Nishita = sunrise).
// Prefer MatchDayContext / MatchCalendar when kaala neighbors matter.
func (c *Collection) MatchDay(day DayAngas) []Match {
	return c.MatchDayContext(DayContext{Sunrise: day, Nishita: day})
}

// MatchDayContext matches non-relative rules against the day's kaala samples.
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

// MatchCalendar matches a civil-day range, filling neighbor samples when unset
// (unless the range looks like a static/frozen ephemeris).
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
		if !static && i > 0 && days[i].PrevAfterSunrise.TithiNumber == 0 && days[i].PrevAfterSunrise.NakshatraNumber == 0 {
			days[i].PrevAfterSunrise = days[i-1].AfterSunrise
		}
		if !static && i > 0 && days[i].PrevAfterSunriseShort.TithiNumber == 0 && days[i].PrevAfterSunriseShort.NakshatraNumber == 0 {
			days[i].PrevAfterSunriseShort = days[i-1].AfterSunriseShort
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
		if !static && i+1 < n && days[i].NextAfterSunrise.TithiNumber == 0 && days[i].NextAfterSunrise.NakshatraNumber == 0 {
			days[i].NextAfterSunrise = days[i+1].AfterSunrise
		}
		if !static && i+1 < n && days[i].NextAfterSunriseShort.TithiNumber == 0 && days[i].NextAfterSunriseShort.NakshatraNumber == 0 {
			days[i].NextAfterSunriseShort = days[i+1].AfterSunriseShort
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
	if isSmartaEkadashiRule(r) {
		return c.matchSmartaEkadashi(r, ctx)
	}
	if isJanmashtamiSmartaPriority(r.Timing.Priority) {
		return c.matchSmartaJanmashtami(r, ctx)
	}
	if isJanmashtamiVaishnavaPriority(r.Timing.Priority) {
		return c.matchVaishnavaJanmashtami(r, ctx)
	}
	if isHolikaDrikPriority(r.Timing.Priority) {
		return c.matchHolikaDrik(r, ctx)
	}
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

func isHolikaDrikPriority(p string) bool {
	switch strings.ToLower(strings.TrimSpace(p)) {
	case "holika_drik", "drik_holika":
		return true
	default:
		return false
	}
}

func (c *Collection) matchHolikaDrik(r Rule, ctx DayContext) (Match, bool) {
	if !ctx.HolikaObserves {
		return Match{}, false
	}
	if strings.ToLower(r.Timing.AngaType) != "tithi" || r.Timing.AngaNumber != 15 {
		return Match{}, false
	}
	return Match{
		ID:       r.ID,
		Name:     r.DisplayName(),
		Tags:     append([]string(nil), r.Tags...),
		Anga:     "tithi",
		Priority: r.Timing.Priority,
	}, true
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
