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

// DailyProvider supplies a muhurta day table (DIP).
type DailyProvider interface {
	Daily(ctx context.Context, req muhurta.DailyRequest) (*muhurta.DailyResult, error)
}

// PanchangProvider supplies sunrise angas for calendar gates (DIP).
type PanchangProvider interface {
	Daily(ctx context.Context, req panchang.DailyRequest) (*panchang.DailyResult, error)
}

// Service scores purpose muhurtas using providers + purpose catalog.
type Service struct {
	Daily    DailyProvider
	Panchang PanchangProvider
	Catalog  *Catalog
}

// ForRequest asks for ranked windows for one purpose on a civil date.
type ForRequest struct {
	Location       domain.Location
	Date           time.Time
	Ayanamsa       ephemeris.Ayanamsa
	Purpose        string
	BirthNakshatra int
	BirthRashi     int
	BirthDate      time.Time // civil birth date for life-day gates
	Limit          int       // max windows; 0 → 10
}

// ForResult is the electional response DTO.
type ForResult struct {
	Date           string              `json:"date"`
	Timezone       string              `json:"timezone"`
	Purpose        string              `json:"purpose"`
	PurposeEN      string              `json:"purpose_name"`
	Tags           []string            `json:"tags,omitempty"`
	Eligible       bool                `json:"eligible"`
	GateReasons    []string            `json:"gate_reasons,omitempty"`
	LifeDay        int                 `json:"life_day,omitempty"`
	ExpectedDates  []string            `json:"expected_dates,omitempty"`
	Windows        []ScoredWindow      `json:"windows"`
	Tarabalam      *muhurta.TaraResult `json:"tarabalam,omitempty"`
	Notes          []string            `json:"notes,omitempty"`
}

// ValidateRequest checks required anchor params before computation.
func ValidateRequest(rule PurposeRule, req ForRequest) error {
	if rule.RequiredAnchor == "birth_date" && req.BirthDate.IsZero() {
		return fmt.Errorf("%w for purpose %q", ErrBirthDateRequired, rule.ID)
	}
	return nil
}

// For returns ranked auspicious windows for the purpose.
func (s *Service) For(ctx context.Context, req ForRequest) (*ForResult, error) {
	if s.Daily == nil || s.Catalog == nil {
		return nil, fmt.Errorf("electional: missing daily provider or catalog")
	}
	rule, ok := s.Catalog.Get(req.Purpose)
	if !ok {
		return nil, fmt.Errorf("%w %q", ErrUnknownPurpose, req.Purpose)
	}
	if err := ValidateRequest(rule, req); err != nil {
		return nil, err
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

	eligible := true
	var gateReasons []string
	var expectedDates []string

	if RuleNeedsGates(rule) {
		if s.Panchang == nil {
			return nil, fmt.Errorf("electional: panchang provider required for gated purpose %q", rule.ID)
		}
		panch, err := s.Panchang.Daily(ctx, panchang.DailyRequest{
			Location: req.Location, Date: req.Date, Ayanamsa: req.Ayanamsa,
		})
		if err != nil {
			return nil, err
		}
		snap := DaySnapshotFromPanchang(panch)
		eligible, gateReasons = CheckGates(rule, snap, anchor)
		if len(rule.AllowedLifeDays) > 0 && !req.BirthDate.IsZero() {
			expectedDates = ExpectedLifeDayDates(req.BirthDate, locTZ, rule.AllowedLifeDays...)
		}
	} else if len(rule.AllowedLifeDays) > 0 {
		eligible, gateReasons = CheckGates(rule, DaySnapshot{}, anchor)
		if !req.BirthDate.IsZero() {
			expectedDates = ExpectedLifeDayDates(req.BirthDate, locTZ, rule.AllowedLifeDays...)
		}
	}

	res := &ForResult{
		Date:          formatCivilDate(req.Date, locTZ),
		Timezone:      req.Location.Timezone,
		Purpose:       rule.ID,
		PurposeEN:     rule.NameEN,
		Tags:          rule.Tags,
		Eligible:      eligible,
		GateReasons:   gateReasons,
		ExpectedDates: expectedDates,
		Windows:       nil,
	}
	if ld := anchor.LifeDayValue(); ld > 0 {
		res.LifeDay = ld
	}

	if !eligible {
		return res, nil
	}

	day, err := s.Daily.Daily(ctx, muhurta.DailyRequest{
		Location:       req.Location,
		Date:           req.Date,
		Ayanamsa:       req.Ayanamsa,
		BirthNakshatra: req.BirthNakshatra,
		BirthRashi:     req.BirthRashi,
	})
	if err != nil {
		return nil, err
	}
	res.Date = day.Date
	res.Timezone = day.Timezone

	wins := ScoreDay(day, rule, day.Tarabalam)
	limit := req.Limit
	if limit <= 0 {
		limit = 10
	}
	if len(wins) > limit {
		wins = wins[:limit]
	}
	if loc, err := domain.LoadLocation(day.Timezone); err == nil {
		for i := range wins {
			wins[i].StartLocal = domain.FormatLocalClock12(wins[i].Start, loc)
			wins[i].EndLocal = domain.FormatLocalClock12(wins[i].End, loc)
		}
	}
	res.Windows = wins
	res.Tarabalam = day.Tarabalam

	if rule.RequireAuspTara && req.BirthNakshatra == 0 {
		res.Notes = append(res.Notes, "purpose prefers auspicious tarabalam; pass birth_nakshatra")
	}
	return res, nil
}

func formatCivilDate(d time.Time, loc *time.Location) string {
	y, m, day := d.In(loc).Date()
	return time.Date(y, m, day, 0, 0, 0, 0, loc).Format("2006-01-02")
}

// Purposes returns catalog metadata for API discovery.
func (s *Service) Purposes() []PurposeSummary {
	if s.Catalog == nil {
		return nil
	}
	return s.Catalog.List()
}
