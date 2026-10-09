// Package fake provides an in-memory Ephemeris for unit tests (no CGO).
package fake

import (
	"context"
	"math"
	"sync"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

// Ephemeris is a deterministic test double.
// Longitudes are linear in JD around configurable base values.
type Ephemeris struct {
	mu sync.Mutex

	SunLon0  float64
	MoonLon0 float64
	SunSpeed float64 // deg/day
	MoonSpeed float64
	BaseJD   domain.JulianDay

	AyanamsaDeg float64

	// FixedSunriseOffsetDays after BaseJD for sunrise; sunset = sunrise + DayLengthDays.
	SunriseOffsetDays float64
	DayLengthDays     float64
	// MoonriseOffsetDays after BaseJD day fraction for moonrise (0 → default 0.4).
	MoonriseOffsetDays float64
}

// New returns a fake with Sun/Moon near a typical Cancer/Ashwini configuration.
func New() *Ephemeris {
	return &Ephemeris{
		SunLon0:           110.0, // Cancer-ish sidereal
		MoonLon0:          5.0,   // Ashwini-ish
		SunSpeed:          0.9856,
		MoonSpeed:         13.176,
		BaseJD:            2461240.5, // ~2026-08-05 noon-ish
		AyanamsaDeg:       24.2,
		SunriseOffsetDays: -0.25, // 06:00 relative to BaseJD noon → actually BaseJD is noon so -0.25 = 06:00
		DayLengthDays:     0.55,  // ~13.2h
	}
}

func (e *Ephemeris) Close() error { return nil }

func (e *Ephemeris) AyanamsaDegrees(_ context.Context, _ domain.JulianDay, _ ephemeris.Ayanamsa) (float64, error) {
	return e.AyanamsaDeg, nil
}

func (e *Ephemeris) Positions(_ context.Context, jd domain.JulianDay, _ ephemeris.Ayanamsa, bodies []ephemeris.Body) ([]ephemeris.Position, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	dt := float64(jd - e.BaseJD)
	out := make([]ephemeris.Position, 0, len(bodies))
	for _, b := range bodies {
		var lon, speed float64
		switch b {
		case ephemeris.Sun:
			lon, speed = e.SunLon0+e.SunSpeed*dt, e.SunSpeed
		case ephemeris.Moon:
			lon, speed = e.MoonLon0+e.MoonSpeed*dt, e.MoonSpeed
		case ephemeris.Mercury:
			lon, speed = e.SunLon0+10+1.2*dt, 1.2
		case ephemeris.Venus:
			lon, speed = e.SunLon0+40+1.0*dt, 1.0
		case ephemeris.Mars:
			lon, speed = e.SunLon0-50+0.5*dt, 0.5
		case ephemeris.Jupiter:
			lon, speed = e.SunLon0+20+0.08*dt, 0.08
		case ephemeris.Saturn:
			lon, speed = 350+0.03*dt, 0.03
		case ephemeris.Rahu:
			lon, speed = 200-0.05*dt, -0.05
		case ephemeris.Ketu:
			lon, speed = ephemeris.Norm360(200-0.05*dt+180), -0.05
		default:
			lon, speed = 0, 0
		}
		out = append(out, ephemeris.Position{
			Body:       b,
			Longitude:  ephemeris.Norm360(lon),
			Speed:      speed,
			Retrograde: speed < 0,
		})
	}
	return out, nil
}

func (e *Ephemeris) Sunrise(_ context.Context, loc domain.Location, after domain.JulianDay) (domain.JulianDay, error) {
	if err := ephemeris.ValidateLocation(loc); err != nil {
		return 0, err
	}
	if math.Abs(loc.Latitude) > 66 {
		return 0, domain.ErrNoSunrise
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	// Sunrise of the civil day containing `after`, using fixed offset from BaseJD day number.
	day := math.Floor(float64(after))
	baseDay := math.Floor(float64(e.BaseJD))
	sr := domain.JulianDay(day + (float64(e.BaseJD) - baseDay) + e.SunriseOffsetDays)
	if sr < after {
		sr += 1
	}
	return sr, nil
}

func (e *Ephemeris) Sunset(ctx context.Context, loc domain.Location, after domain.JulianDay) (domain.JulianDay, error) {
	sr, err := e.Sunrise(ctx, loc, after)
	if err != nil {
		return 0, err
	}
	ss := sr + domain.JulianDay(e.DayLengthDays)
	if ss < after {
		sr2, err := e.Sunrise(ctx, loc, after+0.0001)
		if err != nil {
			return 0, err
		}
		return sr2 + domain.JulianDay(e.DayLengthDays), nil
	}
	return ss, nil
}

// moonOffset returns the day-fraction offset for fake moonrise.
func (e *Ephemeris) moonOffset() float64 {
	if e.MoonriseOffsetDays != 0 {
		return e.MoonriseOffsetDays
	}
	return 0.4
}

func (e *Ephemeris) Moonrise(_ context.Context, loc domain.Location, after domain.JulianDay) (domain.JulianDay, error) {
	if err := ephemeris.ValidateLocation(loc); err != nil {
		return 0, err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	day := math.Floor(float64(after))
	baseDay := math.Floor(float64(e.BaseJD))
	mr := domain.JulianDay(day + (float64(e.BaseJD) - baseDay) + e.moonOffset())
	if mr < after {
		mr += 1
	}
	return mr, nil
}

func (e *Ephemeris) Moonset(ctx context.Context, loc domain.Location, after domain.JulianDay) (domain.JulianDay, error) {
	mr, err := e.Moonrise(ctx, loc, after)
	if err != nil {
		return 0, err
	}
	// ~12.5 hours after moonrise for a simple fake.
	ms := mr + 0.52
	if ms < after {
		mr2, err := e.Moonrise(ctx, loc, after+0.0001)
		if err != nil {
			return 0, err
		}
		return mr2 + 0.52, nil
	}
	return ms, nil
}

// Ascendant returns a simplified sidereal ASC (same formula kundali used historically).
func (e *Ephemeris) Ascendant(ctx context.Context, jd domain.JulianDay, loc domain.Location, aya ephemeris.Ayanamsa) (float64, error) {
	ang, err := e.Angles(ctx, jd, loc, aya)
	if err != nil {
		return 0, err
	}
	return ang.Asc, nil
}

// Angles returns approximate sidereal Asc and MC (MC ≈ Asc+90 for characterization).
func (e *Ephemeris) Angles(ctx context.Context, jd domain.JulianDay, loc domain.Location, aya ephemeris.Ayanamsa) (ephemeris.ChartAngles, error) {
	if err := ephemeris.ValidateLocation(loc); err != nil {
		return ephemeris.ChartAngles{}, err
	}
	ayaDeg, err := e.AyanamsaDegrees(ctx, jd, aya)
	if err != nil {
		return ephemeris.ChartAngles{}, err
	}
	trop := approximateAscendant(jd, loc.Latitude, loc.Longitude)
	asc := ephemeris.Norm360(trop - ayaDeg)
	return ephemeris.ChartAngles{Asc: asc, MC: ephemeris.Norm360(asc + 90)}, nil
}

// Declination approximates equatorial declination from tropical ecliptic longitude (lat≈0).
func (e *Ephemeris) Declination(ctx context.Context, jd domain.JulianDay, b ephemeris.Body) (float64, error) {
	ps, err := e.Positions(ctx, jd, ephemeris.AyanamsaLahiri, []ephemeris.Body{b})
	if err != nil || len(ps) == 0 {
		return 0, err
	}
	aya, _ := e.AyanamsaDegrees(ctx, jd, ephemeris.AyanamsaLahiri)
	trop := ephemeris.Norm360(ps[0].Longitude + aya)
	rad := math.Pi / 180
	return math.Asin(math.Sin(23.45*rad)*math.Sin(trop*rad)) / rad, nil
}

// Aphelion returns a fixed characterization aphelion for inner/outer grahas.
func (e *Ephemeris) Aphelion(_ context.Context, _ domain.JulianDay, b ephemeris.Body, _ ephemeris.Ayanamsa) (float64, error) {
	switch b {
	case ephemeris.Mercury:
		return 77.0, nil
	case ephemeris.Venus:
		return 131.0, nil
	default:
		return 0, nil
	}
}

// HelioLongitude approximates heliocentric longitude as mean longitude for fake.
func (e *Ephemeris) HelioLongitude(ctx context.Context, jd domain.JulianDay, b ephemeris.Body, aya ephemeris.Ayanamsa) (float64, error) {
	ps, err := e.Positions(ctx, jd, aya, []ephemeris.Body{b})
	if err != nil || len(ps) == 0 {
		return 0, err
	}
	return ps[0].Longitude, nil
}

func approximateAscendant(jd domain.JulianDay, lat, lon float64) float64 {
	T := (float64(jd) - 2451545.0) / 36525.0
	gst := 280.46061837 + 360.98564736629*(float64(jd)-2451545.0) + 0.000387933*T*T
	lst := ephemeris.Norm360(gst + lon)
	eps := 23.439291 - 0.0130042*T
	latR := lat * math.Pi / 180
	epsR := eps * math.Pi / 180
	lstR := lst * math.Pi / 180
	y := -math.Cos(lstR)
	x := math.Sin(lstR)*math.Cos(epsR) + math.Tan(latR)*math.Sin(epsR)
	asc := math.Atan2(y, x) * 180 / math.Pi
	return ephemeris.Norm360(asc)
}

// LagnaSource labels this adapter for kundali JSON.
func (e *Ephemeris) LagnaSource() string { return "approx" }
