package electional

import (
	"context"
	"fmt"
	"sync"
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
	Eph      ephemeris.BodyLongitudes
	Eclipse  EclipseFinder
	BS       BSConverter
	Catalog  *Catalog

	cacheMu      sync.Mutex
	chaturmas    map[chaturmasCacheKey]ChaturmasBounds
	eclipseSutak map[eclipseBSYearKey][]SutakInterval
}

type chaturmasCacheKey struct {
	year     int
	lat      float64
	lon      float64
	tz       string
	ayanamsa ephemeris.Ayanamsa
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
	Category       string              `json:"category,omitempty"`
	UIMode         string              `json:"ui_mode,omitempty"`
	Eligible       bool                `json:"eligible"`
	GateReasons    []string            `json:"gate_reasons,omitempty"`
	LifeDay        int                 `json:"life_day,omitempty"`
	ExpectedDates  []string            `json:"expected_dates,omitempty"`
	BestTimes      []ScoredWindow      `json:"best_times,omitempty"`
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

	ev, err := s.EvaluateDay(ctx, rule, req, nil)
	if err != nil {
		return nil, err
	}

	return &ForResult{
		Date:          ev.Date,
		Timezone:      ev.Timezone,
		Purpose:       rule.ID,
		PurposeEN:     rule.NameEN,
		Tags:          rule.Tags,
		Category:      rule.Category,
		UIMode:        rule.UIMode,
		Eligible:      ev.Eligible,
		GateReasons:   ev.GateReasons,
		LifeDay:       ev.LifeDay,
		ExpectedDates: ev.ExpectedDates,
		BestTimes:     ev.BestTimes,
		Windows:       ev.Windows,
		Tarabalam:     ev.Tarabalam,
		Notes:         ev.Notes,
	}, nil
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
