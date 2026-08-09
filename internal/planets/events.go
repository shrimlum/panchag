// Package planets finds planetary events (ingress, stations) and sankranti from ephemeris samples.
package planets

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/sankranti"
)

// EventType classifies a planetary event.
type EventType string

const (
	EventSignIngress   EventType = "sign_ingress"
	EventNakshatraIngress EventType = "nakshatra_ingress"
	EventStation       EventType = "station" // retrograde/direct
	EventSankranti     EventType = "sankranti"
)

// Event is a discrete planetary occurrence.
type Event struct {
	Type      EventType `json:"type"`
	Body      string    `json:"body,omitempty"`
	Time      time.Time `json:"time"`
	Detail    string    `json:"detail"`
	Longitude float64   `json:"longitude,omitempty"`
	Name      string    `json:"name,omitempty"`       // sankranti primary name
	Names     []string  `json:"names,omitempty"`      // common aliases
	IntoSign  int       `json:"into_sign,omitempty"` // 1–12 for sankranti
}

// Service scans ephemeris samples for events.
type Service struct {
	Eph       ephemeris.Ephemeris
	Sankranti *sankranti.Service // optional; precise Sun sankranti when set
}

// RangeRequest asks for events in [From, To].
type RangeRequest struct {
	From     time.Time
	To       time.Time
	Ayanamsa ephemeris.Ayanamsa
	Step     time.Duration // sample step; default 6h
}

var scanBodies = []ephemeris.Body{
	ephemeris.Sun, ephemeris.Moon, ephemeris.Mercury, ephemeris.Venus,
	ephemeris.Mars, ephemeris.Jupiter, ephemeris.Saturn,
}

// Events finds sign ingresses and retrograde stations in the range.
func (s *Service) Events(ctx context.Context, req RangeRequest) ([]Event, error) {
	if s.Eph == nil {
		return nil, fmt.Errorf("planets: nil ephemeris")
	}
	if !req.To.After(req.From) {
		return nil, fmt.Errorf("planets: empty range")
	}
	step := req.Step
	if step <= 0 {
		step = 6 * time.Hour
	}

	type sample struct {
		t   time.Time
		pos map[ephemeris.Body]ephemeris.Position
	}
	var samples []sample
	for t := req.From; !t.After(req.To); t = t.Add(step) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		jd := ephemeris.TimeToJulianDay(t)
		ps, err := s.Eph.Positions(ctx, jd, req.Ayanamsa, scanBodies)
		if err != nil {
			return nil, err
		}
		m := map[ephemeris.Body]ephemeris.Position{}
		for _, p := range ps {
			m[p.Body] = p
		}
		samples = append(samples, sample{t: t, pos: m})
	}
	if len(samples) < 2 {
		return nil, nil
	}

	var out []Event
	for _, b := range scanBodies {
		for i := 1; i < len(samples); i++ {
			a, ok1 := samples[i-1].pos[b]
			c, ok2 := samples[i].pos[b]
			if !ok1 || !ok2 {
				continue
			}
			signA, nameA := anga.SignFromLongitude(a.Longitude)
			signC, nameC := anga.SignFromLongitude(c.Longitude)
			if signA != signC {
				// Approximate crossing time by linear interpolation in longitude.
				crossLon := float64(signC-1) * 30
				if signC < signA { // wrapped
					crossLon = float64(signA) * 30
					if crossLon >= 360 {
						crossLon = 0
					}
				}
				frac := interpFrac(a.Longitude, c.Longitude, crossLon)
				tm := samples[i-1].t.Add(time.Duration(frac * float64(samples[i].t.Sub(samples[i-1].t))))
				detail := fmt.Sprintf("%s enters %s", anga.BodyName(b), nameC)
				typ := EventSignIngress
				if b == ephemeris.Sun {
					// Precise sankranti times come from Sankranti service below.
					continue
				}
				out = append(out, Event{Type: typ, Body: anga.BodyName(b), Time: tm, Detail: detail, Longitude: crossLon})
			}
			// Station: speed sign flip
			if a.Speed == 0 || c.Speed == 0 {
				continue
			}
			if (a.Speed > 0 && c.Speed < 0) || (a.Speed < 0 && c.Speed > 0) {
				frac := math.Abs(a.Speed) / (math.Abs(a.Speed) + math.Abs(c.Speed))
				tm := samples[i-1].t.Add(time.Duration(frac * float64(samples[i].t.Sub(samples[i-1].t))))
				dir := "stations retrograde"
				if c.Speed > 0 {
					dir = "stations direct"
				}
				out = append(out, Event{
					Type: EventStation, Body: anga.BodyName(b), Time: tm,
					Detail: fmt.Sprintf("%s %s", anga.BodyName(b), dir), Longitude: c.Longitude,
				})
			}
			_ = nameA
		}
	}
	skEvs, err := s.sankrantiEvents(ctx, req)
	if err != nil {
		return nil, err
	}
	out = append(out, skEvs...)
	return out, nil
}

func (s *Service) sankrantiEvents(ctx context.Context, req RangeRequest) ([]Event, error) {
	sk := s.Sankranti
	if sk == nil {
		sk = &sankranti.Service{Eph: s.Eph}
	}
	var out []Event
	t := req.From
	for t.Before(req.To) {
		ing, err := sk.NextIngress(ctx, t, req.Ayanamsa)
		if err != nil {
			return out, nil // no more within horizon
		}
		if ing.Time.After(req.To) {
			break
		}
		out = append(out, Event{
			Type:      EventSankranti,
			Body:      "Sun",
			Time:      ing.Time,
			Detail:    fmt.Sprintf("%s — Sun enters %s", ing.PrimaryName, ing.Rashi),
			Longitude: ing.Longitude,
			Name:      ing.PrimaryName,
			Names:     append([]string(nil), ing.CommonNames...),
			IntoSign:  ing.IntoSign,
		})
		t = ing.Time.Add(time.Minute)
	}
	return out, nil
}

func interpFrac(lon0, lon1, target float64) float64 {
	lon0 = ephemeris.Norm360(lon0)
	lon1 = ephemeris.Norm360(lon1)
	target = ephemeris.Norm360(target)
	d01 := ephemeris.Norm360(lon1 - lon0)
	d0t := ephemeris.Norm360(target - lon0)
	if d01 < 1e-9 {
		return 0.5
	}
	f := d0t / d01
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}
	return f
}

// NextSankranti finds the next Sun sign ingress at or after from.
func (s *Service) NextSankranti(ctx context.Context, from time.Time, aya ephemeris.Ayanamsa) (*Event, error) {
	sk := s.Sankranti
	if sk == nil {
		sk = &sankranti.Service{Eph: s.Eph}
	}
	ing, err := sk.NextIngress(ctx, from, aya)
	if err != nil {
		return nil, err
	}
	return &Event{
		Type:      EventSankranti,
		Body:      "Sun",
		Time:      ing.Time,
		Detail:    fmt.Sprintf("Sankranti: Sun enters %s", ing.Rashi),
		Longitude: ing.Longitude,
	}, nil
}
