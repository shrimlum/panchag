// Package kundali casts a janma kundali (birth chart) from ephemeris positions.
package kundali

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/dasha"
	"github.com/shrimlum/panchang/internal/dignity"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/varga"
)

// HouseSystem selects house calculation method.
type HouseSystem string

const (
	WholeSign HouseSystem = "whole_sign"
)

// PlanetInChart is a graha placement in the natal chart.
type PlanetInChart struct {
	Name       string  `json:"name"`
	Longitude  float64 `json:"longitude"`
	Sign       string  `json:"sign"`
	SignNumber int     `json:"sign_number"`
	Degrees    int     `json:"degrees"`
	Minutes    int     `json:"minutes"`
	Seconds    int     `json:"seconds"`
	House      int     `json:"house"` // 1–12 whole-sign from lagna
	Dignity    string  `json:"dignity"`
	Strength   float64 `json:"strength"`
	Retrograde bool    `json:"retrograde"`
	Speed      float64 `json:"speed_per_day"`
}

// War is a graha yuddha (planets within 1°).
type War struct {
	Planet1  string  `json:"planet1"`
	Planet2  string  `json:"planet2"`
	Distance float64 `json:"distance_deg"`
	Victor   string  `json:"victor"` // faster planet
}

// Chart is a complete janma kundali response.
type Chart struct {
	BirthTime   time.Time                    `json:"birth_time"`
	Timezone    string                       `json:"timezone"`
	Latitude    float64                      `json:"latitude"`
	Longitude   float64                      `json:"longitude"`
	Ayanamsa    string                       `json:"ayanamsa"`
	HouseSystem string                       `json:"house_system"`
	Lagna       float64                      `json:"lagna_longitude"`
	LagnaSign   string                       `json:"lagna_sign"`
	LagnaSource string                       `json:"lagna_source,omitempty"` // houses_ex | approx
	Planets     []PlanetInChart              `json:"planets"`
	Wars        []War                        `json:"graha_yuddha"`
	Vargas      map[string][]varga.Placement `json:"vargas,omitempty"`
	Dasha       *dasha.Result                `json:"vimshottari,omitempty"`
}

// Service builds kundali charts.
type Service struct {
	Eph ephemeris.Ephemeris
}

// Request is birth data for a chart.
type Request struct {
	Location    domain.Location
	BirthTime   time.Time // instant in time (use UTC or with location zone)
	Ayanamsa    ephemeris.Ayanamsa
	HouseSystem HouseSystem
	At          time.Time // for dasha "now"; default BirthTime
	IncludeVargas bool
	IncludeDasha  bool
}

var chartBodies = []ephemeris.Body{
	ephemeris.Sun, ephemeris.Moon, ephemeris.Mars, ephemeris.Mercury,
	ephemeris.Jupiter, ephemeris.Venus, ephemeris.Saturn, ephemeris.Rahu, ephemeris.Ketu,
}

// Cast computes a Whole Sign kundali.
func (s *Service) Cast(ctx context.Context, req Request) (*Chart, error) {
	if s.Eph == nil {
		return nil, fmt.Errorf("kundali: nil ephemeris")
	}
	if err := ephemeris.ValidateLocation(req.Location); err != nil {
		return nil, err
	}
	hs := req.HouseSystem
	if hs == "" {
		hs = WholeSign
	}
	if hs != WholeSign {
		return nil, fmt.Errorf("kundali: unsupported house system %q", hs)
	}
	tz := req.Location.Timezone
	if tz == "" {
		tz = "UTC"
	}
	jd := ephemeris.TimeToJulianDay(req.BirthTime.UTC())
	lagna, err := s.Eph.Ascendant(ctx, jd, req.Location, req.Ayanamsa)
	if err != nil {
		return nil, err
	}
	_, lagnaSign := anga.SignFromLongitude(lagna)
	lagnaSignNum, _ := anga.SignFromLongitude(lagna)

	pos, err := s.Eph.Positions(ctx, jd, req.Ayanamsa, chartBodies)
	if err != nil {
		return nil, err
	}

	planets := make([]PlanetInChart, 0, len(pos))
	for _, p := range pos {
		sn, sign := anga.SignFromLongitude(p.Longitude)
		deg, min, sec := anga.DMS(p.Longitude)
		house := wholeSignHouse(lagnaSignNum, sn)
		dig := dignity.Of(p.Body, sn)
		planets = append(planets, PlanetInChart{
			Name: anga.BodyName(p.Body), Longitude: p.Longitude,
			Sign: sign, SignNumber: sn, Degrees: deg, Minutes: min, Seconds: sec,
			House: house, Dignity: string(dig), Strength: dignity.StrengthScore(dig),
			Retrograde: p.Retrograde, Speed: p.Speed,
		})
	}

	chart := &Chart{
		BirthTime: req.BirthTime.UTC(), Timezone: tz,
		Latitude: req.Location.Latitude, Longitude: req.Location.Longitude,
		Ayanamsa: req.Ayanamsa.String(), HouseSystem: string(hs),
		Lagna: lagna, LagnaSign: lagnaSign, LagnaSource: lagnaSourceOf(s.Eph), Planets: planets,
		Wars: grahaYuddha(pos),
	}

	if req.IncludeVargas {
		chart.Vargas = map[string][]varga.Placement{}
		for _, id := range []varga.ChartID{varga.D1, varga.D2, varga.D3, varga.D7, varga.D9, varga.D10, varga.D12, varga.D30, varga.D60} {
			pl, err := varga.Chart(pos, id)
			if err != nil {
				return nil, err
			}
			chart.Vargas[string(id)] = pl
		}
	}
	if req.IncludeDasha {
		var moonLon float64
		for _, p := range pos {
			if p.Body == ephemeris.Moon {
				moonLon = p.Longitude
				break
			}
		}
		at := req.At
		if at.IsZero() {
			at = req.BirthTime
		}
		dres, err := dasha.FromMoonLongitude(moonLon, req.BirthTime.UTC(), at.UTC())
		if err != nil {
			return nil, err
		}
		chart.Dasha = dres
	}
	return chart, nil
}

// LagnaSourcer optionally labels how Ascendant was computed.
type LagnaSourcer interface {
	LagnaSource() string
}

func lagnaSourceOf(eph ephemeris.Ephemeris) string {
	if s, ok := eph.(LagnaSourcer); ok {
		return s.LagnaSource()
	}
	return "ascendant_port"
}

func wholeSignHouse(lagnaSign, planetSign int) int {
	h := (planetSign - lagnaSign + 12) % 12
	return h + 1
}

func grahaYuddha(pos []ephemeris.Position) []War {
	var wars []War
	// Exclude Sun, Moon, Rahu, Ketu from classical graha yuddha among tara grahas.
	eligible := map[ephemeris.Body]bool{
		ephemeris.Mars: true, ephemeris.Mercury: true, ephemeris.Jupiter: true,
		ephemeris.Venus: true, ephemeris.Saturn: true,
	}
	for i := 0; i < len(pos); i++ {
		if !eligible[pos[i].Body] {
			continue
		}
		for j := i + 1; j < len(pos); j++ {
			if !eligible[pos[j].Body] {
				continue
			}
			d := math.Abs(ephemeris.DeltaAngle(pos[i].Longitude, pos[j].Longitude))
			if d >= 1 {
				continue
			}
			victor := anga.BodyName(pos[i].Body)
			if math.Abs(pos[j].Speed) > math.Abs(pos[i].Speed) {
				victor = anga.BodyName(pos[j].Body)
			}
			wars = append(wars, War{
				Planet1: anga.BodyName(pos[i].Body), Planet2: anga.BodyName(pos[j].Body),
				Distance: d, Victor: victor,
			})
		}
	}
	return wars
}
