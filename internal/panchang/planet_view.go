package panchang

import (
	"context"
	"fmt"

	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

var allBodies = []ephemeris.Body{
	ephemeris.Sun, ephemeris.Moon, ephemeris.Mars, ephemeris.Mercury,
	ephemeris.Jupiter, ephemeris.Venus, ephemeris.Saturn, ephemeris.Rahu, ephemeris.Ketu,
}

// planetViews returns display data for all grahas at jd.
func (s *Service) planetViews(ctx context.Context, jd domain.JulianDay, aya ephemeris.Ayanamsa) ([]PlanetView, error) {
	allPos, err := s.Eph.Positions(ctx, jd, aya, allBodies)
	if err != nil {
		return nil, fmt.Errorf("all positions: %w", err)
	}
	planets := make([]PlanetView, 0, len(allPos))
	for _, p := range allPos {
		sn, sign := anga.SignFromLongitude(p.Longitude)
		deg, min, sec := anga.DMS(p.Longitude)
		planets = append(planets, PlanetView{
			Name:       anga.BodyName(p.Body),
			Sign:       sign,
			SignNumber: sn,
			Degrees:    deg,
			Minutes:    min,
			Seconds:    sec,
			Longitude:  p.Longitude,
			Speed:      p.Speed,
			Retrograde: p.Retrograde,
		})
	}
	return planets, nil
}
