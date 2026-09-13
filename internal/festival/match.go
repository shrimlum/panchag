package festival

import (
	"strings"
	"unicode"

	"github.com/shrimlum/panchang/internal/anga"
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
	Sunrise       DayAngas
	Nishita       DayAngas // zero-value angas if not computed; kaala nishita then falls back to sunrise
	Arunodaya     DayAngas // sunrise−96m; for Vaishnava Ekadashi (priority=vaishnava)
	PrevSunrise   DayAngas // previous civil day's sunrise; enables puurvaviddha vriddhi handling
	NextSunrise   DayAngas // next civil day's sunrise; enables puurvaviddha kshaya tithi observance
	PrevArunodaya DayAngas // previous civil day's Arunodaya; Vaishnava Viddha/kshaya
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
// (falls back to sunrise if Nishita unset); अरुणोदयः / arunodaya → Arunodaya.
// Unknown kaala falls back to sunrise.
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
// Priority vaishnava (Ekadashi tithi 11/26): Madhva/Drik Arunodaya observance via
// internal/vaishnava — parallel to Smarta Udaya IDs, never a replacement.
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
		if !static && i+1 < n && days[i].NextSunrise.TithiNumber == 0 && days[i].NextSunrise.NakshatraNumber == 0 {
			days[i].NextSunrise = days[i+1].Sunrise
		}
		if !static && i > 0 && days[i].PrevArunodaya.TithiNumber == 0 && days[i].PrevArunodaya.NakshatraNumber == 0 {
			days[i].PrevArunodaya = days[i-1].Arunodaya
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
	sample := sampleForKaala(r.Timing.Kaala, ctx)
	if !monthOK(r.Timing, sample) {
		return Match{}, false
	}
	if !adhikaOK(r.Timing, sample) {
		return Match{}, false
	}
	ok, angaLabel := angaMatches(r.Timing, sample)
	kshaya := false
	if !ok && isPuurvaviddha(r.Timing.Priority) && isSunriseKaala(r.Timing.Kaala) &&
		strings.ToLower(r.Timing.AngaType) == "tithi" &&
		kshayaTithiObservance(r.Timing.AngaNumber, sample, ctx.NextSunrise) {
		ok = true
		angaLabel = "tithi"
		kshaya = true
	}
	if !ok {
		return Match{}, false
	}
	// Puurvaviddha Udaya: on vriddhi, only the first civil day observes.
	if !kshaya && isPuurvaviddha(r.Timing.Priority) && isSunriseKaala(r.Timing.Kaala) {
		if prevHasTargetAnga(r.Timing, ctx.PrevSunrise) {
			return Match{}, false
		}
	}
	return Match{
		ID:       r.ID,
		Name:     matchName(r, sample),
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
	if !vaishnava.ObservesEkadashi(target, ctx.PrevArunodaya.TithiNumber, ctx.Arunodaya.TithiNumber) {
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

func isPuurvaviddha(p string) bool {
	switch strings.ToLower(strings.TrimSpace(p)) {
	case "", "puurvaviddha", "purvaviddha":
		return true
	default:
		return false
	}
}

func isSunriseKaala(kaala string) bool {
	switch normalizeKaala(kaala) {
	case "", "suryodaya", "udaya", "सूर्योदयः", "सूर्योदय":
		return true
	case "nishita", "nishithah", "निशीथः", "निशीथ":
		return false
	case "arunodaya", "अरुणोदयः", "अरुणोदय":
		return false
	default:
		return true // unknown → sunrise
	}
}

func prevHasTargetAnga(t Timing, prev DayAngas) bool {
	if prev.TithiNumber == 0 && prev.NakshatraNumber == 0 && prev.YogaNumber == 0 {
		return false // unset
	}
	ok, _ := angaMatches(t, prev)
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
	default:
		// सूर्योदयः, empty, unknown → sunrise
		return ctx.Sunrise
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
