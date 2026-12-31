package rashifal

import (
	"context"
	"fmt"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

// Service computes Moon-sign gochara Rashifal.
type Service struct {
	Eph ephemeris.Ephemeris
}

// Request is common input for period endpoints.
type Request struct {
	Location domain.Location
	Ayanamsa ephemeris.Ayanamsa
	Rashi    int // optional 1–12 filter; 0 = all
	// Date anchors daily/weekly (civil YYYY-MM-DD).
	Date time.Time
	// Year/Month anchor monthly/yearly.
	Year  int
	Month time.Month
}

// Result is the API payload for any period.
type Result struct {
	Period      PeriodKind      `json:"period"`
	Scheme      string          `json:"scheme"`
	ScoreGuide  ScoreGuide      `json:"score_guide"`
	Timezone    string          `json:"timezone"`
	Date        string          `json:"date,omitempty"` // daily
	From        string          `json:"from,omitempty"`
	To          string          `json:"to,omitempty"`
	SampleCount int             `json:"sample_count,omitempty"`
	Sunrise     time.Time       `json:"sunrise,omitempty"` // daily or mid-period snapshot
	Transit     TransitSnapshot `json:"transit"`
	Signs       []SignEntry     `json:"signs"`
}

// Daily scores gochara at local sunrise on Date.
func (s *Service) Daily(ctx context.Context, req Request) (*Result, error) {
	return s.period(ctx, req, PeriodDay)
}

// Weekly scores Mon–Sun week containing Date.
func (s *Service) Weekly(ctx context.Context, req Request) (*Result, error) {
	return s.period(ctx, req, PeriodWeek)
}

// Monthly scores Gregorian Year/Month.
func (s *Service) Monthly(ctx context.Context, req Request) (*Result, error) {
	return s.period(ctx, req, PeriodMonth)
}

// Yearly scores Gregorian Year.
func (s *Service) Yearly(ctx context.Context, req Request) (*Result, error) {
	return s.period(ctx, req, PeriodYear)
}

func (s *Service) period(ctx context.Context, req Request, kind PeriodKind) (*Result, error) {
	if s.Eph == nil {
		return nil, fmt.Errorf("rashifal: nil ephemeris")
	}
	if err := ephemeris.ValidateLocation(req.Location); err != nil {
		return nil, err
	}
	tz := req.Location.Timezone
	if tz == "" {
		tz = "UTC"
	}
	locTZ, err := domain.LoadLocation(tz)
	if err != nil {
		return nil, err
	}
	aya := req.Ayanamsa

	from, to, err := resolveWindow(kind, req, locTZ)
	if err != nil {
		return nil, err
	}
	samples := sampleDays(kind, from, to)
	if len(samples) == 0 {
		return nil, fmt.Errorf("rashifal: empty sample set")
	}

	dailySigns := make([][]SignEntry, 0, len(samples))
	var midTransit TransitSnapshot
	var midSunrise time.Time
	midIdx := midSample(len(samples))

	for i, day := range samples {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		rashis, transit, sunrise, err := s.snapshotAtSunrise(ctx, req.Location, day, aya)
		if err != nil {
			return nil, err
		}
		signs, err := ScoreAllSigns(rashis, req.Rashi)
		if err != nil {
			return nil, err
		}
		dailySigns = append(dailySigns, signs)
		if i == midIdx {
			midTransit = transit
			midSunrise = sunrise
		}
	}

	var signs []SignEntry
	if kind == PeriodDay {
		signs = dailySigns[0]
	} else {
		signs = aggregateSigns(dailySigns, 2)
	}

	res := &Result{
		Period:      kind,
		Scheme:      SchemeMoonSignGocharaV2,
		ScoreGuide:  ScoreGuideV2(),
		Timezone:    tz,
		From:        from.String(),
		To:          to.String(),
		SampleCount: len(samples),
		Sunrise:     midSunrise,
		Transit:     midTransit,
		Signs:       signs,
	}
	if kind == PeriodDay {
		res.Date = from.String()
		res.From = ""
		res.To = ""
		res.SampleCount = 0
	}
	return res, nil
}

func resolveWindow(kind PeriodKind, req Request, locTZ *time.Location) (from, to civilDate, err error) {
	switch kind {
	case PeriodDay:
		if req.Date.IsZero() {
			return civilDate{}, civilDate{}, fmt.Errorf("rashifal: date required")
		}
		d := civilFromTime(req.Date)
		return d, d, nil
	case PeriodWeek:
		if req.Date.IsZero() {
			return civilDate{}, civilDate{}, fmt.Errorf("rashifal: date required")
		}
		from, to = weekBoundsMonSun(req.Date, locTZ)
		return from, to, nil
	case PeriodMonth:
		if req.Year == 0 || req.Month < 1 || req.Month > 12 {
			return civilDate{}, civilDate{}, fmt.Errorf("rashifal: year and month required")
		}
		from, to = monthBounds(req.Year, req.Month)
		return from, to, nil
	case PeriodYear:
		if req.Year == 0 {
			return civilDate{}, civilDate{}, fmt.Errorf("rashifal: year required")
		}
		from, to = yearBounds(req.Year)
		return from, to, nil
	default:
		return civilDate{}, civilDate{}, fmt.Errorf("rashifal: unknown period")
	}
}
