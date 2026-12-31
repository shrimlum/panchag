package season

import (
	"context"
	"fmt"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

// Service finds tropical equinoxes and solstices for a Gregorian year.
type Service struct {
	Finder *CrossingFinder
}

// NewService builds a season service over an ephemeris (fake or Swiss).
func NewService(eph ephemeris.Ephemeris) *Service {
	return &Service{Finder: NewCrossingFinder(NewEphTropicalSun(eph))}
}

// YearRequest asks for the four cardinal events in a Gregorian year.
type YearRequest struct {
	Year int
	TZ   string // optional IANA tz for time_local only
}

// YearResult is the API payload for one year.
type YearResult struct {
	Year   int     `json:"year"`
	Scheme string  `json:"scheme"`
	TZ     string  `json:"timezone,omitempty"`
	Events []Event `json:"events"`
}

// ForYear returns the four tropical cardinals whose UTC civil year equals Year.
func (s *Service) ForYear(ctx context.Context, req YearRequest) (*YearResult, error) {
	if s == nil || s.Finder == nil {
		return nil, fmt.Errorf("season: nil service")
	}
	if req.Year < 1 || req.Year > 9999 {
		return nil, fmt.Errorf("season: invalid year")
	}
	from := time.Date(req.Year, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(req.Year+1, 1, 5, 0, 0, 0, 0, time.UTC)
	all, err := s.Finder.FindInRange(ctx, from, to)
	if err != nil {
		return nil, err
	}
	var events []Event
	for _, e := range all {
		if e.Time.UTC().Year() == req.Year {
			events = append(events, e)
		}
	}
	if len(events) != 4 {
		return nil, fmt.Errorf("season: expected 4 events for %d, got %d", req.Year, len(events))
	}

	tz := req.TZ
	if tz != "" {
		loc, err := domain.LoadLocation(tz)
		if err != nil {
			return nil, err
		}
		for i := range events {
			events[i].TimeLocal = domain.FormatLocalClock12(events[i].Time, loc)
		}
	}

	return &YearResult{
		Year:   req.Year,
		Scheme: SchemeTropicalSunCardinalsV1,
		TZ:     tz,
		Events: events,
	}, nil
}
