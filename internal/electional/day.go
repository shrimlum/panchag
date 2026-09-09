package electional

import (
	"context"
	"fmt"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/muhurta"
	"github.com/shrimlum/panchang/internal/panchang"
)

// DayEvaluation is the result of scoring one civil day for a purpose.
type DayEvaluation struct {
	Date          string
	Timezone      string
	Tithi         string
	Nakshatra     string
	Eligible      bool
	GateReasons   []string
	LifeDay       int
	ExpectedDates []string
	Windows       []ScoredWindow
	BestTimes     []ScoredWindow
	Tarabalam     *muhurta.TaraResult
	Notes         []string
}

// MonthDayResult is one ranked day in a month scan.
type MonthDayResult struct {
	Date        string         `json:"date"`
	Tithi       string         `json:"tithi,omitempty"`
	Nakshatra   string         `json:"nakshatra,omitempty"`
	BestScore   int            `json:"best_score"`
	BestTime    *ScoredWindow  `json:"best_time,omitempty"`
	WindowCount int            `json:"window_count"`
}

// MonthRequest asks for ranked eligible days in a Gregorian month.
type MonthRequest struct {
	Location       domain.Location
	Year           int
	Month          int
	Ayanamsa       ephemeris.Ayanamsa
	Purpose        string
	BirthNakshatra int
	BirthRashi     int
	BirthDate      time.Time
	Limit          int
}

// MonthResult is the month electional scan response.
type MonthResult struct {
	Year         int              `json:"year"`
	Month        int              `json:"month"`
	Purpose      string           `json:"purpose"`
	PurposeEN    string           `json:"purpose_name"`
	Timezone     string           `json:"timezone"`
	ScannedDays  int              `json:"scanned_days"`
	EligibleDays int              `json:"eligible_days"`
	Days         []MonthDayResult `json:"days"`
}

func (s *Service) enrichSnapshot(ctx context.Context, rule PurposeRule, req ForRequest, snap DaySnapshot, ec *EvalContext) (DaySnapshot, error) {
	out := snap
	if rule.ForbidChaturmas {
		if ec != nil && ec.Chaturmas != nil {
			out.Chaturmas = InChaturmas(snap.Sunrise, *ec.Chaturmas)
		} else {
			y, _, _ := req.Date.In(time.UTC).Date()
			b, err := s.chaturmasBounds(ctx, req, y)
			if err != nil {
				return out, err
			}
			out.Chaturmas = InChaturmas(snap.Sunrise, b)
		}
	}
	if rule.ForbidEclipseSutak && ec != nil {
		next := snap.NextSunrise
		if next.IsZero() {
			next = snap.Sunrise.Add(24 * time.Hour)
		}
		out.EclipseSutak = DayOverlapsSutak(snap.Sunrise, next, ec.SutakIntervals)
	}
	if RuleNeedsEphemeris(rule) && s.Eph != nil {
		cf, err := CombustAtSunrise(ctx, s.Eph, snap.Sunrise, req.Location, req.Ayanamsa)
		if err != nil {
			return out, err
		}
		out.ShukraCombust = cf.Shukra
		out.GuruCombust = cf.Guru
	}
	return out, nil
}

func (s *Service) chaturmasBounds(ctx context.Context, req ForRequest, year int) (ChaturmasBounds, error) {
	key := chaturmasCacheKey{
		year:     year,
		lat:      domain.FormatCoord6(req.Location.Latitude),
		lon:      domain.FormatCoord6(req.Location.Longitude),
		tz:       req.Location.Timezone,
		ayanamsa: req.Ayanamsa,
	}
	s.cacheMu.Lock()
	if s.chaturmas != nil {
		if b, ok := s.chaturmas[key]; ok {
			s.cacheMu.Unlock()
			return b, nil
		}
	}
	s.cacheMu.Unlock()

	b, err := FindChaturmasBounds(ctx, s.Panchang, req.Location, year, req.Ayanamsa)
	if err != nil {
		return ChaturmasBounds{}, err
	}

	s.cacheMu.Lock()
	if s.chaturmas == nil {
		s.chaturmas = make(map[chaturmasCacheKey]ChaturmasBounds)
	}
	s.chaturmas[key] = b
	s.cacheMu.Unlock()
	return b, nil
}

// EvaluateDay scores one civil date for a purpose. ec may be preloaded for month scans.
func (s *Service) EvaluateDay(ctx context.Context, rule PurposeRule, req ForRequest, ec *EvalContext) (DayEvaluation, error) {
	if s.Daily == nil {
		return DayEvaluation{}, fmt.Errorf("electional: missing daily provider")
	}
	locTZ, err := domain.LoadLocation(req.Location.Timezone)
	if err != nil {
		locTZ = time.UTC
	}
	anchor := AnchorContext{
		BirthDate: req.BirthDate,
		QueryDate: req.Date,
		Location:  locTZ,
	}

	ev := DayEvaluation{
		Date:     formatCivilDate(req.Date, locTZ),
		Timezone: req.Location.Timezone,
		Eligible: true,
	}

	if ec == nil && (RuleNeedsChaturmasBounds(rule) || RuleNeedsEclipseSutak(rule)) {
		var err error
		ec, err = s.buildEvalContext(ctx, rule, req.Location, req.Date, req.Date, req.Ayanamsa)
		if err != nil {
			return ev, err
		}
	}

	var snap DaySnapshot
	var panchRes *panchang.DailyResult

	if RuleNeedsPanchangSnapshot(rule) {
		if s.Panchang == nil {
			return ev, fmt.Errorf("electional: panchang provider required for gated purpose %q", rule.ID)
		}
		var err error
		panchRes, err = s.Panchang.Daily(ctx, panchang.DailyRequest{
			Location: req.Location, Date: req.Date, Ayanamsa: req.Ayanamsa,
		})
		if err != nil {
			return ev, err
		}
		snap = DaySnapshotFromPanchang(panchRes)
		ev.Tithi = panchRes.Tithi.Paksha + " " + panchRes.Tithi.Name
		ev.Nakshatra = panchRes.Nakshatra.Name

		if RuleNeedsGates(rule) {
			snap, err = s.enrichSnapshot(ctx, rule, req, snap, ec)
			if err != nil {
				return ev, err
			}

			eligible, reasons := CheckGates(rule, snap, anchor)
			ev.Eligible = eligible
			ev.GateReasons = reasons
			if len(rule.AllowedLifeDays) > 0 && !req.BirthDate.IsZero() {
				ev.ExpectedDates = ExpectedLifeDayDates(req.BirthDate, locTZ, rule.AllowedLifeDays...)
			}
		}
	} else if len(rule.AllowedLifeDays) > 0 {
		eligible, reasons := CheckGates(rule, DaySnapshot{}, anchor)
		ev.Eligible = eligible
		ev.GateReasons = reasons
		if !req.BirthDate.IsZero() {
			ev.ExpectedDates = ExpectedLifeDayDates(req.BirthDate, locTZ, rule.AllowedLifeDays...)
		}
	}

	if ld := anchor.LifeDayValue(); ld > 0 {
		ev.LifeDay = ld
	}
	if !ev.Eligible {
		return ev, nil
	}

	day, err := s.Daily.Daily(ctx, muhurta.DailyRequest{
		Location:       req.Location,
		Date:           req.Date,
		Ayanamsa:       req.Ayanamsa,
		BirthNakshatra: req.BirthNakshatra,
		BirthRashi:     req.BirthRashi,
	})
	if err != nil {
		return ev, err
	}
	ev.Date = day.Date
	ev.Timezone = day.Timezone
	if ev.Tithi == "" && panchRes != nil {
		ev.Tithi = panchRes.Tithi.Paksha + " " + panchRes.Tithi.Name
		ev.Nakshatra = panchRes.Nakshatra.Name
	}

	wins := ScoreDay(day, rule, day.Tarabalam)
	wins = ApplyDayBoosts(wins, snap, rule)
	wins = FilterWindows(wins, rule, locTZ)
	if needsWindowAngaGates(rule) && s.Eph != nil {
		sampler := NewCachedAngasSampler(ctx, s.Eph, req.Location, req.Ayanamsa, day.Sunrise, nextSunriseForDay(day, panchRes))
		wins, err = ApplyWindowGates(ctx, sampler, wins, rule)
		if err != nil {
			return ev, err
		}
	}
	wins = annotateLocal(wins, locTZ)

	limit := req.Limit
	if limit <= 0 {
		limit = 10
	}
	if len(wins) > limit {
		wins = wins[:limit]
	}
	ev.Windows = wins
	ev.BestTimes = BestTimes(wins, defaultBestTimesN)
	ev.BestTimes = annotateLocal(ev.BestTimes, locTZ)
	ev.Tarabalam = day.Tarabalam

	if len(wins) == 0 && ev.Eligible {
		ev.Notes = append(ev.Notes, "no window meets minimum duration or start-time rules")
	}
	if rule.RequireAuspTara && req.BirthNakshatra == 0 {
		ev.Notes = append(ev.Notes, "purpose prefers auspicious tarabalam; pass birth_nakshatra")
	}
	return ev, nil
}

func nextSunriseForDay(day *muhurta.DailyResult, panch *panchang.DailyResult) time.Time {
	if day != nil && !day.NextSunrise.IsZero() {
		return day.NextSunrise
	}
	if panch != nil && !panch.NextSunrise.IsZero() {
		return panch.NextSunrise
	}
	if day != nil && len(day.Hora) > 0 {
		return day.Hora[len(day.Hora)-1].End
	}
	if day != nil && !day.Sunrise.IsZero() {
		return day.Sunrise.Add(24 * time.Hour)
	}
	return time.Time{}
}

func annotateLocal(wins []ScoredWindow, loc *time.Location) []ScoredWindow {
	if loc == nil {
		return wins
	}
	for i := range wins {
		wins[i].StartLocal = domain.FormatLocalClock12(wins[i].Start, loc)
		wins[i].EndLocal = domain.FormatLocalClock12(wins[i].End, loc)
	}
	return wins
}

// Month returns ranked eligible days for year-calendar purposes.
func (s *Service) Month(ctx context.Context, req MonthRequest) (*MonthResult, error) {
	if s.Catalog == nil {
		return nil, fmt.Errorf("electional: missing catalog")
	}
	rule, ok := s.Catalog.Get(req.Purpose)
	if !ok {
		return nil, fmt.Errorf("%w %q", ErrUnknownPurpose, req.Purpose)
	}
	if err := ValidateRequest(rule, ForRequest{Purpose: req.Purpose, BirthDate: req.BirthDate}); err != nil {
		return nil, err
	}
	if rule.UIMode != "year_calendar" {
		return nil, fmt.Errorf("%w: purpose %q ui_mode=%q; use /muhurta/for or /muhurta/daily",
			ErrUnsupportedMonthPurpose, req.Purpose, rule.UIMode)
	}
	if req.Year < 1 || req.Month < 1 || req.Month > 12 {
		return nil, fmt.Errorf("electional: invalid year/month")
	}

	start := time.Date(req.Year, time.Month(req.Month), 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, -1)
	ec, err := s.buildEvalContext(ctx, rule, req.Location, start, end, req.Ayanamsa)
	if err != nil {
		return nil, err
	}
	var evals []DayEvaluation
	for d := start; d.Month() == start.Month() && d.Year() == start.Year(); d = d.AddDate(0, 0, 1) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		ev, err := s.EvaluateDay(ctx, rule, ForRequest{
			Location: req.Location, Date: d, Ayanamsa: req.Ayanamsa,
			Purpose: req.Purpose, BirthNakshatra: req.BirthNakshatra,
			BirthRashi: req.BirthRashi, BirthDate: req.BirthDate,
		}, ec)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", d.Format("2006-01-02"), err)
		}
		evals = append(evals, ev)
	}

	ranked := RankDays(evals)
	limit := req.Limit
	if limit <= 0 {
		limit = 7
	}
	if len(ranked) > limit {
		ranked = ranked[:limit]
	}
	eligible := 0
	for _, e := range evals {
		if e.Eligible && len(e.Windows) > 0 {
			eligible++
		}
	}
	return &MonthResult{
		Year: req.Year, Month: req.Month,
		Purpose: rule.ID, PurposeEN: rule.NameEN,
		Timezone: req.Location.Timezone,
		ScannedDays: len(evals), EligibleDays: eligible, Days: ranked,
	}, nil
}
