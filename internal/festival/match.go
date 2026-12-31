package festival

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
