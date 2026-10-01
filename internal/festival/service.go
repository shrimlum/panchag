package festival

import (
	"context"
	"fmt"
	"time"

	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/bhadra"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ekadashi"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/holika"
	"github.com/shrimlum/panchang/internal/muhurta"
	"github.com/shrimlum/panchang/internal/panchang"
	"github.com/shrimlum/panchang/internal/vaishnava"
)

// Service matches festivals using daily panchang angas.
type Service struct {
	Rules    *Collection
	Panchang panchang.Backend
}

// DayRequest asks for festivals on one civil date.
type DayRequest struct {
	Location domain.Location
	Date     time.Time
	Ayanamsa ephemeris.Ayanamsa
}

// DayResult is the festival list for a date.
type DayResult struct {
	Date      string  `json:"date"`
	Timezone  string  `json:"timezone"`
	Festivals []Match `json:"festivals"`
}

// Day computes festivals for a single civil date at location.
func (s *Service) Day(ctx context.Context, req DayRequest) (*DayResult, error) {
	if s.Panchang == nil || s.Rules == nil {
		return nil, fmt.Errorf("festival: missing panchang or rules")
	}
	dayCtx, err := s.dayContext(ctx, req.Location, req.Date, req.Ayanamsa)
	if err != nil {
		return nil, err
	}
	prevCtx, prevErr := s.dayContext(ctx, req.Location, req.Date.AddDate(0, 0, -1), req.Ayanamsa)
	nextCtx, nextErr := s.dayContext(ctx, req.Location, req.Date.AddDate(0, 0, 1), req.Ayanamsa)
	static := prevErr == nil && nextErr == nil &&
		sameDayAngas(prevCtx.Sunrise, dayCtx.Sunrise) &&
		sameDayAngas(nextCtx.Sunrise, dayCtx.Sunrise)
	if prevErr == nil {
		dayCtx.PrevArunodaya = prevCtx.Arunodaya
		dayCtx.PrevNishita = prevCtx.Nishita
		dayCtx.PrevNishitaStart = prevCtx.NishitaStart
		dayCtx.PrevPradosh = prevCtx.Pradosh
		dayCtx.PrevMadhyahna = prevCtx.Madhyahna
		dayCtx.PrevAparahna = prevCtx.Aparahna
		dayCtx.PrevAfterSunrise = prevCtx.AfterSunrise
		dayCtx.PrevAfterSunriseShort = prevCtx.AfterSunriseShort
		if !static {
			dayCtx.PrevSunrise = prevCtx.Sunrise
		}
	}
	if nextErr == nil {
		dayCtx.NextSunrise = nextCtx.Sunrise
		dayCtx.NextNishita = nextCtx.Nishita
		dayCtx.NextNishitaStart = nextCtx.NishitaStart
		dayCtx.NextPradosh = nextCtx.Pradosh
		dayCtx.NextMadhyahna = nextCtx.Madhyahna
		dayCtx.NextAparahna = nextCtx.Aparahna
		dayCtx.NextAfterSunrise = nextCtx.AfterSunrise
		dayCtx.NextAfterSunriseShort = nextCtx.AfterSunriseShort
		if !static {
			dayCtx.NextArunodaya = nextCtx.Arunodaya
		}
	}
	// Resolve Holika across prev/today/next so carry-forward and vriddhi collapse work.
	{
		var stretch []DayContext
		todayIdx := 0
		if prevErr == nil {
			stretch = append(stretch, prevCtx)
			todayIdx = 1
		}
		stretch = append(stretch, dayCtx)
		if nextErr == nil {
			stretch = append(stretch, nextCtx)
		}
		resolveHolikaNeighbors(stretch)
		dayCtx = stretch[todayIdx]
	}
	if !static {
		ahead := []int{dayCtx.Sunrise.TithiNumber}
		for off := 1; off <= 8; off++ {
			nc, err := s.dayContext(ctx, req.Location, req.Date.AddDate(0, 0, off), req.Ayanamsa)
			if err != nil || nc.Sunrise.TithiNumber == 0 {
				break
			}
			ahead = append(ahead, nc.Sunrise.TithiNumber)
		}
		dayCtx.UpcomingSunriseTithis = ahead
	}
	festivals := s.Rules.MatchDayContext(dayCtx)
	seen := map[string]bool{}
	for _, m := range festivals {
		seen[m.ID] = true
	}
	for _, r := range s.Rules.Rules {
		if r.Timing.AnchorFestivalID == "" {
			continue
		}
		srcDate := req.Date.AddDate(0, 0, -r.Timing.Offset)
		srcCtx, err := s.dayContext(ctx, req.Location, srcDate, req.Ayanamsa)
		if err != nil {
			return nil, err
		}
		anchorHit := false
		for _, m := range s.Rules.MatchDayContext(srcCtx) {
			if m.ID == r.Timing.AnchorFestivalID {
				anchorHit = true
				break
			}
		}
		if !anchorHit || seen[r.ID] {
			continue
		}
		festivals = append(festivals, Match{
			ID:       r.ID,
			Name:     r.DisplayName(),
			Tags:     append([]string(nil), r.Tags...),
			Anga:     "relative",
			Priority: r.Timing.Priority,
		})
		seen[r.ID] = true
	}
	festivals = FilterByLocation(festivals, req.Location)
	y, m, d := req.Date.Date()
	tz := req.Location.Timezone
	if tz == "" {
		tz = "UTC"
	}
	return &DayResult{
		Date:      fmt.Sprintf("%04d-%02d-%02d", y, m, d),
		Timezone:  tz,
		Festivals: festivals,
	}, nil
}

// MonthRequest asks for festivals across a Gregorian month.
type MonthRequest struct {
	Location domain.Location
	Year     int
	Month    time.Month
	Ayanamsa ephemeris.Ayanamsa
}

// MonthDay is one day in a month calendar.
type MonthDay struct {
	Date      string  `json:"date"`
	Tithi     string  `json:"tithi"`
	Nakshatra string  `json:"nakshatra"`
	Festivals []Match `json:"festivals"`
}

// MonthResult is a month festival calendar.
type MonthResult struct {
	Year  int        `json:"year"`
	Month int        `json:"month"`
	Days  []MonthDay `json:"days"`
}

// Month computes festivals for each day of a Gregorian month.
func (s *Service) Month(ctx context.Context, req MonthRequest) (*MonthResult, error) {
	if req.Year < 1 || req.Month < 1 || req.Month > 12 {
		return nil, fmt.Errorf("festival: invalid year/month")
	}
	start := time.Date(req.Year, req.Month, 1, 0, 0, 0, 0, time.UTC)
	pad := relativePad(s.Rules)
	var contexts []DayContext
	var meta []struct {
		date, tithi, nak string
		civil            time.Time
	}
	for d := start.AddDate(0, 0, -pad); !d.After(start.AddDate(0, 1, pad-1)); d = d.AddDate(0, 0, 1) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		daily, err := s.Panchang.Daily(ctx, panchang.DailyRequest{
			Location: req.Location,
			Date:     d,
			Ayanamsa: req.Ayanamsa,
		})
		if err != nil {
			return nil, fmt.Errorf("%s: %w", d.Format("2006-01-02"), err)
		}
		dc, err := s.contextFromDaily(ctx, req.Location, req.Ayanamsa, daily)
		if err != nil {
			return nil, err
		}
		contexts = append(contexts, dc)
		meta = append(meta, struct {
			date, tithi, nak string
			civil            time.Time
		}{daily.Date, daily.Tithi.Paksha + " " + daily.Tithi.Name, daily.Nakshatra.Name, d})
	}
	resolveHolikaNeighbors(contexts)
	allMatches := s.Rules.MatchCalendar(contexts)
	var days []MonthDay
	for i, m := range meta {
		if m.civil.Month() != req.Month || m.civil.Year() != req.Year {
			continue
		}
		days = append(days, MonthDay{
			Date:      m.date,
			Tithi:     m.tithi,
			Nakshatra: m.nak,
			Festivals: FilterByLocation(allMatches[i], req.Location),
		})
	}
	return &MonthResult{Year: req.Year, Month: int(req.Month), Days: days}, nil
}

func (s *Service) dayContext(ctx context.Context, loc domain.Location, date time.Time, aya ephemeris.Ayanamsa) (DayContext, error) {
	daily, err := s.Panchang.Daily(ctx, panchang.DailyRequest{
		Location: loc, Date: date, Ayanamsa: aya,
	})
	if err != nil {
		return DayContext{}, err
	}
	return s.contextFromDaily(ctx, loc, aya, daily)
}

func (s *Service) contextFromDaily(ctx context.Context, loc domain.Location, aya ephemeris.Ayanamsa, daily *panchang.DailyResult) (DayContext, error) {
	solar := daily.SolarMonth.Number
	if solar == 0 {
		for _, p := range daily.Planets {
			if p.Name == "Sun" {
				solar = p.SignNumber
				break
			}
		}
	}
	sunrise := FromPanchang(daily.Tithi, daily.Nakshatra, daily.Yoga, daily.Vara, daily.LunarMonth, solar)
	if daily.SolarMonth.IsSankrantiDay {
		sunrise.SankrantiInto = daily.SolarMonth.Sankranti.IntoSign
	}

	stamp := func(na DayAngas) DayAngas {
		na.LunarMonth = sunrise.LunarMonth
		na.SolarMonth = sunrise.SolarMonth
		na.WeekdayIndex = sunrise.WeekdayIndex
		na.SankrantiInto = sunrise.SankrantiInto
		na.Adhika = sunrise.Adhika
		return na
	}

	nishitaAngas := sunrise
	nishitaStartAngas := sunrise
	if nish, ok := muhurta.Nishita(daily.Sunset, daily.NextSunrise); ok {
		mid := nish.Start.Add(nish.End.Sub(nish.Start) / 2)
		if na, err := s.angasAt(ctx, aya, mid); err == nil {
			nishitaAngas = stamp(na)
		}
		// Nishita start: catch Ashtami that expires before midpoint (Janmashtami).
		if na, err := s.angasAt(ctx, aya, nish.Start); err == nil {
			nishitaStartAngas = stamp(na)
		}
	}

	arunodayaAngas := sunrise
	arun := vaishnava.ArunodayaInstant(daily.Sunrise)
	if na, err := s.angasAt(ctx, aya, arun); err == nil {
		arunodayaAngas = stamp(na)
	}

	pradoshAngas := sunrise
	pradoshT := daily.Sunset.Add(12 * time.Minute)
	if na, err := s.angasAt(ctx, aya, pradoshT); err == nil {
		pradoshAngas = stamp(na)
	}

	madhyahnaAngas := sunrise
	if daily.Sunset.After(daily.Sunrise) {
		mid := daily.Sunrise.Add(daily.Sunset.Sub(daily.Sunrise) / 2)
		if na, err := s.angasAt(ctx, aya, mid); err == nil {
			madhyahnaAngas = stamp(na)
		}
	}

	aparahnaAngas := sunrise
	if parts := muhurta.DayParts(daily.Sunrise, daily.Sunset, 5); len(parts) == 5 {
		mid := parts[3].Start.Add(parts[3].End.Sub(parts[3].Start) / 2)
		if na, err := s.angasAt(ctx, aya, mid); err == nil {
			aparahnaAngas = stamp(na)
		}
	}

	afterSunrise := sunrise
	if na, err := s.angasAt(ctx, aya, daily.Sunrise.Add(ekadashi.AlpaWindow)); err == nil {
		afterSunrise = stamp(na)
	}
	afterSunriseShort := sunrise
	if na, err := s.angasAt(ctx, aya, daily.Sunrise.Add(ekadashi.AlpaShortWindow)); err == nil {
		afterSunriseShort = stamp(na)
	}

	holikaObs, holikaReason := s.evalHolika(ctx, aya, daily, pradoshAngas, pradoshT)

	return DayContext{
		Sunrise:           sunrise,
		Nishita:           nishitaAngas,
		NishitaStart:      nishitaStartAngas,
		Arunodaya:         arunodayaAngas,
		Pradosh:           pradoshAngas,
		Madhyahna:         madhyahnaAngas,
		Aparahna:          aparahnaAngas,
		AfterSunrise:      afterSunrise,
		AfterSunriseShort: afterSunriseShort,
		HolikaObserves:    holikaObs,
		HolikaReason:      holikaReason,
	}, nil
}

func phalgunaPurnima(a DayAngas) bool {
	return a.TithiNumber == 15 && a.LunarMonth == 12
}

func (s *Service) evalHolika(
	ctx context.Context,
	aya ephemeris.Ayanamsa,
	daily *panchang.DailyResult,
	pradoshAngas DayAngas,
	pradoshT time.Time,
) (observes bool, reason string) {
	if daily == nil {
		return false, ""
	}
	eph := s.Panchang.Ephemeris()
	if eph == nil {
		return false, ""
	}
	scanStart := daily.Sunrise.Add(-6 * time.Hour)
	if daily.Sunset.After(daily.Sunrise) {
		scanStart = daily.Sunrise.Add(daily.Sunset.Sub(daily.Sunrise) / 2)
	}
	startJD := ephemeris.TimeToJulianDay(scanStart.UTC())
	endJD := ephemeris.TimeToJulianDay(daily.NextSunrise.UTC())
	karanas, err := anga.KaranasBetween(ctx, eph, startJD, endJD, aya, nil)
	if err != nil {
		return false, ""
	}
	midnight := holika.HinduMidnight(daily.Sunset, daily.NextSunrise)
	vishti, hasVishti := pickVishtiForHolika(karanas, pradoshT, daily.Sunset, daily.NextSunrise)

	active := phalgunaPurnima(pradoshAngas)
	effectivePradosh := pradoshT
	// Purnima may begin shortly after sunset+12m (Drik Holika often starts at Purnima onset).
	if !active && hasVishti && vishti.Start.After(pradoshT) && vishti.Start.Before(midnight) {
		if na, err := s.angasAt(ctx, aya, vishti.Start); err == nil {
			month := daily.LunarMonth.Number
			if month == 0 {
				month = pradoshAngas.LunarMonth
			}
			if na.TithiNumber == 15 && month == 12 {
				active = true
				effectivePradosh = vishti.Start
			}
		}
	}
	if !active {
		return false, ""
	}

	in := holika.Input{
		Sunset: daily.Sunset, NextSunrise: daily.NextSunrise, Pradosh: effectivePradosh,
		PurnimaActiveAtPradosh: true,
	}
	if hasVishti {
		parts, err := bhadra.Split(vishti.Start, vishti.End, bhadra.PairShuklaPurnimaKrishna3)
		if err != nil {
			return false, ""
		}
		in.BhadraStart, in.BhadraEnd = vishti.Start, vishti.End
		in.Punchha, in.Mukha = parts.Punchha, parts.Mukha
	}
	res, ok := holika.ChooseMuhurta(in)
	if !ok {
		return false, ""
	}
	if !holika.ObservesCivilDay(daily.Sunrise, daily.NextSunrise, res.Muhurta.Start) {
		return false, ""
	}
	return true, res.Reason
}

// resolveHolikaNeighbors enforces a single Holika civil day when two consecutive
// evenings qualify: prefer Bhadra-over / after-Bhadra; otherwise keep the later day.
func resolveHolikaNeighbors(days []DayContext) {
	better := func(r string) bool {
		return r == holika.ReasonBhadraOver || r == holika.ReasonAfterBhadra
	}
	for i := 0; i+1 < len(days); i++ {
		if !days[i].HolikaObserves || !days[i+1].HolikaObserves {
			continue
		}
		if better(days[i+1].HolikaReason) && !better(days[i].HolikaReason) {
			days[i].HolikaObserves = false
		} else if better(days[i].HolikaReason) && !better(days[i+1].HolikaReason) {
			days[i+1].HolikaObserves = false
		} else {
			days[i].HolikaObserves = false
		}
	}
}

func pickVishtiForHolika(karanas []anga.KaranaPeriod, pradosh, sunset, nextSunrise time.Time) (anga.KaranaPeriod, bool) {
	var best anga.KaranaPeriod
	found := false
	for _, k := range karanas {
		if k.Name != "Vishti" {
			continue
		}
		coversPradosh := (pradosh.Equal(k.Start) || pradosh.After(k.Start)) && pradosh.Before(k.End)
		overlapsNight := k.End.After(sunset) && k.Start.Before(nextSunrise)
		if !coversPradosh && !overlapsNight {
			continue
		}
		if coversPradosh {
			return k, true
		}
		if !found || k.End.After(best.End) {
			best = k
			found = true
		}
	}
	return best, found
}

func (s *Service) angasAt(ctx context.Context, aya ephemeris.Ayanamsa, t time.Time) (DayAngas, error) {
	jd := ephemeris.TimeToJulianDay(t.UTC())
	pos, err := s.Panchang.Ephemeris().Positions(ctx, jd, aya, []ephemeris.Body{ephemeris.Sun, ephemeris.Moon})
	if err != nil {
		return DayAngas{}, err
	}
	var sun, moon float64
	for _, p := range pos {
		switch p.Body {
		case ephemeris.Sun:
			sun = p.Longitude
		case ephemeris.Moon:
			moon = p.Longitude
		}
	}
	ti, n, y, _ := anga.FromLongitudes(sun, moon)
	return DayAngas{
		TithiNumber:     ti.Number,
		NakshatraNumber: n.Number,
		YogaNumber:      y.Number,
		SolarMonth:      SolarMonthFromSun(sun),
	}, nil
}

func sameDayAngas(a, b DayAngas) bool {
	return a.TithiNumber == b.TithiNumber &&
		a.NakshatraNumber == b.NakshatraNumber &&
		a.YogaNumber == b.YogaNumber &&
		a.LunarMonth == b.LunarMonth &&
		a.Adhika == b.Adhika
}

// relativePad returns days to extend a month calendar so relative offsets resolve.
func relativePad(c *Collection) int {
	pad := 7
	if c == nil {
		return pad
	}
	for _, r := range c.Rules {
		if r.Timing.AnchorFestivalID == "" {
			continue
		}
		o := r.Timing.Offset
		if o < 0 {
			o = -o
		}
		if o+1 > pad {
			pad = o + 1
		}
	}
	return pad
}
