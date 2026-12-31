package sankranti

import (
	"context"
	"fmt"
	"time"

	"github.com/shrimlum/panchang/internal/anga"
	"github.com/shrimlum/panchang/internal/ephemeris"
)

// NextIngress finds the next Sun sign crossing at or after from.
func (s *Service) NextIngress(ctx context.Context, from time.Time, aya ephemeris.Ayanamsa) (*Ingress, error) {
	if s.Eph == nil {
		return nil, fmt.Errorf("sankranti: nil ephemeris")
	}
	t0 := from
	lon0, err := s.sunLon(ctx, t0, aya)
	if err != nil {
		return nil, err
	}
	sign0, _ := anga.SignFromLongitude(lon0)
	prevT, prevLon := t0, lon0
	for t := t0.Add(coarseStep); t.Before(t0.Add(searchHorizon)); t = t.Add(coarseStep) {
		lon, err := s.sunLon(ctx, t, aya)
		if err != nil {
			return nil, err
		}
		sign, _ := anga.SignFromLongitude(lon)
		if sign != sign0 {
			return s.refineCrossing(ctx, prevT, prevLon, t, lon, sign0, sign, aya)
		}
		prevT, prevLon = t, lon
	}
	return nil, fmt.Errorf("sankranti: no ingress within %v", searchHorizon)
}

// PrevIngress finds the most recent Sun sign crossing strictly before from.
func (s *Service) PrevIngress(ctx context.Context, from time.Time, aya ephemeris.Ayanamsa) (*Ingress, error) {
	if s.Eph == nil {
		return nil, fmt.Errorf("sankranti: nil ephemeris")
	}
	t1 := from
	lon1, err := s.sunLon(ctx, t1, aya)
	if err != nil {
		return nil, err
	}
	sign1, _ := anga.SignFromLongitude(lon1)
	nextT, nextLon := t1, lon1
	for t := t1.Add(-coarseStep); t.After(t1.Add(-searchHorizon)); t = t.Add(-coarseStep) {
		lon, err := s.sunLon(ctx, t, aya)
		if err != nil {
			return nil, err
		}
		sign, _ := anga.SignFromLongitude(lon)
		if sign != sign1 {
			ing, err := s.refineCrossing(ctx, t, lon, nextT, nextLon, sign, sign1, aya)
			if err != nil {
				return nil, err
			}
			if !ing.Time.Before(from) {
				sign1 = sign
				nextT, nextLon = t, lon
				continue
			}
			return ing, nil
		}
		nextT, nextLon = t, lon
	}
	return nil, fmt.Errorf("sankranti: no prior ingress within %v", searchHorizon)
}

func (s *Service) refineCrossing(
	ctx context.Context,
	tLo time.Time, lonLo float64,
	tHi time.Time, _ float64,
	fromSign, intoSign int,
	aya ephemeris.Ayanamsa,
) (*Ingress, error) {
	target := float64(intoSign-1) * 30
	if intoSign == 1 && fromSign == 12 {
		target = 0
	}
	lo, hi := tLo, tHi
	for i := 0; i < 48; i++ {
		mid := lo.Add(hi.Sub(lo) / 2)
		lon, err := s.sunLon(ctx, mid, aya)
		if err != nil {
			return nil, err
		}
		if crossedTarget(lonLo, lon, target) {
			hi = mid
		} else {
			lo = mid
		}
	}
	return newIngress(hi, fromSign, intoSign, target), nil
}

func crossedTarget(start, cur, target float64) bool {
	start = ephemeris.Norm360(start)
	cur = ephemeris.Norm360(cur)
	target = ephemeris.Norm360(target)
	need := ephemeris.Norm360(target - start)
	got := ephemeris.Norm360(cur - start)
	return got+1e-9 >= need
}

func newIngress(tm time.Time, fromSign, intoSign int, lon float64) *Ingress {
	if intoSign < 1 || intoSign > 12 {
		intoSign = ((intoSign-1)%12+12)%12 + 1
	}
	return &Ingress{
		Time:        tm.UTC(),
		IntoSign:    intoSign,
		FromSign:    fromSign,
		Rashi:       rashiEN[intoSign],
		RashiSA:     rashiSA[intoSign],
		NameNP:      monthNP[intoSign],
		NameEN:      monthEN[intoSign],
		PrimaryName: PrimaryName(intoSign),
		CommonNames: CommonNames(intoSign),
		Longitude:   lon,
	}
}

// MakeIngress builds a display-ready ingress from packed cache fields.
func MakeIngress(tm time.Time, fromSign, intoSign int, lon float64) Ingress {
	ing := newIngress(tm, fromSign, intoSign, lon)
	if ing == nil {
		return Ingress{}
	}
	return *ing
}

func (s *Service) sunLon(ctx context.Context, t time.Time, aya ephemeris.Ayanamsa) (float64, error) {
	jd := ephemeris.TimeToJulianDay(t)
	ps, err := s.Eph.Positions(ctx, jd, aya, []ephemeris.Body{ephemeris.Sun})
	if err != nil {
		return 0, err
	}
	if len(ps) == 0 {
		return 0, fmt.Errorf("sankranti: no sun position")
	}
	return ps[0].Longitude, nil
}
