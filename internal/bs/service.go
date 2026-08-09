package bs

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Service converts AD↔BS using the civil (NPNS-aligned) calendar by default.
// Astronomical generation and adjustments stay available for study / future self-tuning.
type Service struct {
	mu     sync.RWMutex
	cal    *Calendar // conversion source (civil)
	astro  *Calendar // optional generated astronomy
	adjust *AdjustmentBook
}

// NewService loads calendar JSON from path (civil conversion table).
func NewService(path string) (*Service, error) {
	cal, err := LoadCalendarJSON(path)
	if err != nil {
		return nil, err
	}
	if cal.Scheme == "" || cal.Scheme == SchemeGenerated {
		cal.Scheme = SchemeCivil
	}
	return &Service{cal: cal}, nil
}

// DefaultCivilPath is the public civil month-length table (verify / convert).
func DefaultCivilPath(repoRoot string) string {
	if repoRoot == "" {
		repoRoot = "."
	}
	return filepath.Join(repoRoot, "data", "bs", "reference", "calendar-data.json")
}

// DefaultGeneratedPath is the sankranti-generated calendar (study / adjustments).
func DefaultGeneratedPath(repoRoot string) string {
	if repoRoot == "" {
		repoRoot = "."
	}
	return filepath.Join(repoRoot, "data", "bs", "generated", "calendar-data.json")
}

// DefaultAdjustmentsPath is the learned civil−astro delta book.
func DefaultAdjustmentsPath(repoRoot string) string {
	if repoRoot == "" {
		repoRoot = "."
	}
	return filepath.Join(repoRoot, "data", "bs", "adjustments.json")
}

// LoadDefault loads civil tables for conversion; attaches astro + adjustments when present.
func LoadDefault(repoRoot string) (*Service, error) {
	civilPath := DefaultCivilPath(repoRoot)
	if _, err := os.Stat(civilPath); err != nil {
		return nil, fmt.Errorf("bs: civil calendar missing at %s", civilPath)
	}
	svc, err := NewService(civilPath)
	if err != nil {
		return nil, err
	}
	svc.cal.Scheme = SchemeCivil
	svc.cal.Description = "Nepali civil BS month lengths (NPNS-aligned public tables); conversion source of truth"

	astroPath := DefaultGeneratedPath(repoRoot)
	if astro, err := LoadCalendarJSON(astroPath); err == nil {
		svc.astro = astro
		svc.adjust = ComputeAdjustments(astro, svc.cal)
	}
	if book, err := LoadAdjustmentBookJSON(DefaultAdjustmentsPath(repoRoot)); err == nil {
		svc.adjust = book // prefer on-disk book when present
	}
	return svc, nil
}

// Calendar returns the civil conversion calendar.
func (s *Service) Calendar() *Calendar {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cal
}

// AstroCalendar returns the sankranti-generated calendar if loaded.
func (s *Service) AstroCalendar() *Calendar {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.astro
}

// Adjustments returns civil−astro deltas if available.
func (s *Service) Adjustments() *AdjustmentBook {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.adjust
}

// FromAD converts Gregorian Y-M-D to BS using the civil table.
func (s *Service) FromAD(ad time.Time) (Date, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.cal == nil {
		return Date{}, fmt.Errorf("bs: nil calendar")
	}
	d, err := s.cal.FromAD(ad)
	if err != nil {
		return Date{}, err
	}
	d.Scheme = SchemeCivil
	return d, nil
}

// ToAD converts BS to Gregorian civil date using the civil table.
func (s *Service) ToAD(d Date) (time.Time, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.cal == nil {
		return time.Time{}, fmt.Errorf("bs: nil calendar")
	}
	return s.cal.ToAD(d)
}
