package rashifal

import (
	"context"
	"fmt"
	"time"

	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/muhurta"
	"github.com/shrimlum/panchang/internal/sankranti"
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

// PlanetPos is a transit planet snapshot for JSON.
type PlanetPos struct {
	Body  string  `json:"body"`
	Rashi int     `json:"rashi"`
	Name  string  `json:"name_en"`
	Lon   float64 `json:"longitude"`
}

// TransitSnapshot is shared transit context at the evaluation (or mid-period) sunrise.
type TransitSnapshot struct {
	MoonRashi     int         `json:"moon_rashi"`
	MoonNameEN    string      `json:"moon_name_en"`
	MoonNameNE    string      `json:"moon_name_ne"`
	MoonNakshatra int         `json:"moon_nakshatra"`
	MoonNakName   string      `json:"moon_nakshatra_name"`
	Planets       []PlanetPos `json:"planets"`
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

var scanBodies = []ephemeris.Body{
	ephemeris.Sun, ephemeris.Moon, ephemeris.Mercury, ephemeris.Venus,
	ephemeris.Mars, ephemeris.Jupiter, ephemeris.Saturn, ephemeris.Rahu, ephemeris.Ketu,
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
	minFactorDays := 1
	if kind == PeriodDay {
		signs = dailySigns[0]
	} else {
		if kind == PeriodWeek {
			minFactorDays = 2
		} else {
			minFactorDays = 2
		}
		signs = aggregateSigns(dailySigns, minFactorDays)
	}

	res := &Result{
		Period:     kind,
		Scheme:     SchemeMoonSignGocharaV2,
		ScoreGuide: ScoreGuideV2(),
		Timezone:   tz,
		From:       from.String(),
		To:         to.String(),
		SampleCount: len(samples),
		Sunrise:    midSunrise,
		Transit:    midTransit,
		Signs:      signs,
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

func (s *Service) snapshotAtSunrise(
	ctx context.Context,
	loc domain.Location,
	day civilDate,
	aya ephemeris.Ayanamsa,
) (PlanetRashis, TransitSnapshot, time.Time, error) {
	tz := loc.Timezone
	if tz == "" {
		tz = "UTC"
	}
	dayStart, err := ephemeris.CivilDateStartJD(day.Year, int(day.Month), day.Day, tz)
	if err != nil {
		return PlanetRashis{}, TransitSnapshot{}, time.Time{}, err
	}
	sunriseJD, err := s.Eph.Sunrise(ctx, loc, dayStart)
	if err != nil {
		return PlanetRashis{}, TransitSnapshot{}, time.Time{}, fmt.Errorf("sunrise: %w", err)
	}
	sunrise := ephemeris.JulianDayToTime(sunriseJD)
	pos, err := s.Eph.Positions(ctx, sunriseJD, aya, scanBodies)
	if err != nil {
		return PlanetRashis{}, TransitSnapshot{}, time.Time{}, err
	}

	byBody := map[ephemeris.Body]ephemeris.Position{}
	for _, p := range pos {
		byBody[p.Body] = p
	}
	rashiOf := func(b ephemeris.Body) int {
		p, ok := byBody[b]
		if !ok {
			return 0
		}
		return muhurta.RashiNumberFromLon(p.Longitude)
	}
	rashis := PlanetRashis{
		Sun: rashiOf(ephemeris.Sun), Moon: rashiOf(ephemeris.Moon),
		Mercury: rashiOf(ephemeris.Mercury), Venus: rashiOf(ephemeris.Venus),
		Mars: rashiOf(ephemeris.Mars), Jupiter: rashiOf(ephemeris.Jupiter),
		Saturn: rashiOf(ephemeris.Saturn), Rahu: rashiOf(ephemeris.Rahu),
		Ketu: rashiOf(ephemeris.Ketu),
	}
	if rashis.Ketu == 0 && rashis.Rahu > 0 {
		rashis.Ketu = ((rashis.Rahu-1+6)%12) + 1
	}

	moonLon := 0.0
	if p, ok := byBody[ephemeris.Moon]; ok {
		moonLon = p.Longitude
	}
	_, nak, _, _ := anga.FromLongitudes(0, moonLon)

	planets := make([]PlanetPos, 0, len(scanBodies))
	for _, b := range scanBodies {
		p, ok := byBody[b]
		if !ok {
			continue
		}
		rn := muhurta.RashiNumberFromLon(p.Longitude)
		planets = append(planets, PlanetPos{
			Body:  bodyName(b),
			Rashi: rn,
			Name:  sankranti.RashiNameEN(rn),
			Lon:   p.Longitude,
		})
	}

	transit := TransitSnapshot{
		MoonRashi:     rashis.Moon,
		MoonNameEN:    sankranti.RashiNameEN(rashis.Moon),
		MoonNameNE:    sankranti.RashiNameNE(rashis.Moon),
		MoonNakshatra: nak.Number,
		MoonNakName:   nak.Name,
		Planets:       planets,
	}
	return rashis, transit, sunrise, nil
}

func bodyName(b ephemeris.Body) string {
	switch b {
	case ephemeris.Sun:
		return "sun"
	case ephemeris.Moon:
		return "moon"
	case ephemeris.Mercury:
		return "mercury"
	case ephemeris.Venus:
		return "venus"
	case ephemeris.Mars:
		return "mars"
	case ephemeris.Jupiter:
		return "jupiter"
	case ephemeris.Saturn:
		return "saturn"
	case ephemeris.Rahu:
		return "rahu"
	case ephemeris.Ketu:
		return "ketu"
	default:
		return "unknown"
	}
}
