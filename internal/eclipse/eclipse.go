// Package eclipse detects solar/lunar eclipses.
// Prefers ephemeris.EclipseFinder (Swiss when_* APIs) when the adapter provides it;
// otherwise falls back to coarse Sun/Moon/node geometry.
package eclipse

import (
	"context"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/shrimlum/panchang/internal/ephemeris"
)

// Kind is solar or lunar.
type Kind string

const (
	KindSolar Kind = "solar"
	KindLunar Kind = "lunar"
)

// Eclipse is an eclipse event.
type Eclipse struct {
	Kind      Kind      `json:"kind"`
	Time      time.Time `json:"time"`
	Longitude float64   `json:"longitude,omitempty"`
	Detail    string    `json:"detail"`
	Source    string    `json:"source,omitempty"` // se | geometry
}

// Service scans for eclipses.
type Service struct {
	Eph ephemeris.Ephemeris
}

// FindRequest searches [From, To] for eclipses.
type FindRequest struct {
	From     time.Time
	To       time.Time
	Ayanamsa ephemeris.Ayanamsa
	Step     time.Duration // geometry fallback only
}

// Find returns eclipses in the range.
func (s *Service) Find(ctx context.Context, req FindRequest) ([]Eclipse, error) {
	if s.Eph == nil {
		return nil, fmt.Errorf("eclipse: nil ephemeris")
	}
	if !req.To.After(req.From) {
		return nil, fmt.Errorf("eclipse: empty range")
	}
	if finder, ok := s.Eph.(ephemeris.EclipseFinder); ok {
		from := ephemeris.TimeToJulianDay(req.From.UTC())
		to := ephemeris.TimeToJulianDay(req.To.UTC())
		evs, err := finder.FindEclipses(ctx, from, to)
		if err != nil {
			return nil, err
		}
		out := make([]Eclipse, 0, len(evs))
		for _, e := range evs {
			out = append(out, Eclipse{
				Kind: Kind(e.Kind), Time: e.Peak, Longitude: e.Longitude,
				Detail: e.Detail, Source: "se",
			})
		}
		sort.Slice(out, func(i, j int) bool { return out[i].Time.Before(out[j].Time) })
		return out, nil
	}
	return s.findGeometry(ctx, req)
}

func (s *Service) findGeometry(ctx context.Context, req FindRequest) ([]Eclipse, error) {
	step := req.Step
	if step <= 0 {
		step = 6 * time.Hour
	}
	var out []Eclipse
	var prevElong float64
	var havePrev bool
	for t := req.From; !t.After(req.To); t = t.Add(step) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		jd := ephemeris.TimeToJulianDay(t)
		ps, err := s.Eph.Positions(ctx, jd, req.Ayanamsa, []ephemeris.Body{
			ephemeris.Sun, ephemeris.Moon, ephemeris.Rahu,
		})
		if err != nil {
			return nil, err
		}
		var sun, moon, rahu float64
		for _, p := range ps {
			switch p.Body {
			case ephemeris.Sun:
				sun = p.Longitude
			case ephemeris.Moon:
				moon = p.Longitude
			case ephemeris.Rahu:
				rahu = p.Longitude
			}
		}
		elong := ephemeris.Norm360(moon - sun)
		if havePrev {
			if crossedZero(prevElong, elong) {
				if nearNode(sun, rahu, 18) {
					out = append(out, Eclipse{
						Kind: KindSolar, Time: t, Longitude: sun,
						Detail: "Approximate solar eclipse (new moon near node)",
						Source: "geometry",
					})
				}
			}
			if crossedValue(prevElong, elong, 180) {
				if nearNode(moon, rahu, 18) || nearNode(moon, ephemeris.Norm360(rahu+180), 18) {
					out = append(out, Eclipse{
						Kind: KindLunar, Time: t, Longitude: moon,
						Detail: "Approximate lunar eclipse (full moon near node)",
						Source: "geometry",
					})
				}
			}
		}
		prevElong = elong
		havePrev = true
	}
	return out, nil
}

func nearNode(lon, node, maxSep float64) bool {
	d := math.Abs(ephemeris.DeltaAngle(lon, node))
	return d <= maxSep
}

func crossedZero(a, b float64) bool {
	return (a > 300 && b < 60) || (a > b && a-b > 180)
}

func crossedValue(a, b, target float64) bool {
	da := ephemeris.DeltaAngle(a, target)
	db := ephemeris.DeltaAngle(b, target)
	return da*db < 0 || (math.Abs(db) < 5 && math.Abs(da) > math.Abs(db))
}
