package electional

import (
	"context"
	"fmt"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

// MonthDayResult is one ranked day in a month scan.
type MonthDayResult struct {
	Date        string        `json:"date"`
	Tithi       string        `json:"tithi,omitempty"`
	Nakshatra   string        `json:"nakshatra,omitempty"`
	BestScore   int           `json:"best_score"`
	BestTime    *ScoredWindow `json:"best_time,omitempty"`
	WindowCount int           `json:"window_count"`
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
		Timezone:    req.Location.Timezone,
		ScannedDays: len(evals), EligibleDays: eligible, Days: ranked,
	}, nil
}
