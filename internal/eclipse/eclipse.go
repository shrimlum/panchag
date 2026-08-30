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

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

// Kind is solar or lunar.
type Kind string

const (
	KindSolar Kind = "solar"
	KindLunar Kind = "lunar"
)

// Type is the eclipse classification.
type Type string

const (
	TypeTotal     Type = "total"
	TypeAnnular   Type = "annular"
	TypeHybrid    Type = "hybrid"
	TypePartial   Type = "partial"
	TypePenumbral Type = "penumbral"
	TypeNone      Type = "none"
)

// Eclipse is an eclipse event for API responses.
type Eclipse struct {
	Kind      Kind       `json:"kind"`
	Type      Type       `json:"type"`
	PeakTime  time.Time  `json:"peak_time"`
	PeakLocal string     `json:"peak_local,omitempty"`
	Longitude float64    `json:"longitude,omitempty"`
	Detail    string     `json:"detail,omitempty"`
	Source    string     `json:"source,omitempty"` // se | geometry
	Partial   bool       `json:"partial,omitempty"`
	Total     bool       `json:"total,omitempty"`
	Annular   bool       `json:"annular,omitempty"`
	Penumbral bool       `json:"penumbral,omitempty"`
	Local     *LocalView `json:"local,omitempty"`
	Sutak     *Sutak     `json:"sutak,omitempty"`
	MoonSign      *MoonSign      `json:"moon_sign,omitempty"`
	MoonNakshatra *MoonNakshatra `json:"moon_nakshatra,omitempty"`
	SunSign       *MoonSign      `json:"sun_sign,omitempty"`
	RashiImpacts  *RashiImpacts  `json:"rashi_impacts,omitempty"`
	Viewing       *Viewing       `json:"viewing,omitempty"`
}

// Service scans for eclipses.
type Service struct {
	Eph ephemeris.Ephemeris
}

// FindRequest searches [From, To] for eclipses.
type FindRequest struct {
	From        time.Time
	To          time.Time
	Ayanamsa    ephemeris.Ayanamsa
	Location    *domain.Location // optional observer
	VisibleOnly bool             // when Location set, drop non-visible
	Step        time.Duration    // geometry fallback only
}

// Find returns eclipses in the range.
func (s *Service) Find(ctx context.Context, req FindRequest) ([]Eclipse, error) {
	if s.Eph == nil {
		return nil, fmt.Errorf("eclipse: nil ephemeris")
	}
	if !req.To.After(req.From) {
		return nil, fmt.Errorf("eclipse: empty range")
	}
	tz := ""
	if req.Location != nil {
		tz = req.Location.Timezone
	}
	if finder, ok := s.Eph.(ephemeris.EclipseFinder); ok {
		search := ephemeris.EclipseSearch{
			From: ephemeris.TimeToJulianDay(req.From.UTC()),
			To:   ephemeris.TimeToJulianDay(req.To.UTC()),
		}
		if req.Location != nil {
			loc := *req.Location
			search.Location = &loc
		}
		evs, err := finder.FindEclipses(ctx, search)
		if err != nil {
			return nil, err
		}
		out := make([]Eclipse, 0, len(evs))
		for _, e := range evs {
			ev := eventFromSE(e, tz)
			if err := enrichCultural(ctx, s.Eph, &ev, e.Contacts, req.Ayanamsa, tz, req.Location != nil); err != nil {
				return nil, err
			}
			out = append(out, ev)
		}
		sort.Slice(out, func(i, j int) bool { return out[i].PeakTime.Before(out[j].PeakTime) })
		return filterVisible(out, req.VisibleOnly), nil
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
						Kind: KindSolar, Type: TypePartial, PeakTime: t, Longitude: sun,
						Detail: "Approximate solar eclipse (new moon near node)",
						Source: "geometry", Partial: true,
					})
				}
			}
			if crossedValue(prevElong, elong, 180) {
				if nearNode(moon, rahu, 18) || nearNode(moon, ephemeris.Norm360(rahu+180), 18) {
					out = append(out, Eclipse{
						Kind: KindLunar, Type: TypePartial, PeakTime: t, Longitude: moon,
						Detail: "Approximate lunar eclipse (full moon near node)",
						Source: "geometry", Partial: true,
					})
				}
			}
		}
		prevElong = elong
		havePrev = true
	}
	tz := ""
	if req.Location != nil {
		tz = req.Location.Timezone
	}
	for i := range out {
		if err := enrichCultural(ctx, s.Eph, &out[i], ephemeris.EclipseContacts{}, req.Ayanamsa, tz, req.Location != nil); err != nil {
			return nil, err
		}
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
