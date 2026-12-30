package festival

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
