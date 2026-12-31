package electional

import (
	"context"
	"fmt"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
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
			snap, err = s.enrichSnapshot(ctx, rule, req, locTZ, snap, ec)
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
