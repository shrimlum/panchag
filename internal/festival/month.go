package festival

import (
	"context"
	"fmt"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/panchang"
)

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
