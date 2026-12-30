package electional

import (
	"context"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/eclipse"
)

// EclipseFinder loads eclipses for electional Sutak gates.
type EclipseFinder interface {
	Find(ctx context.Context, req eclipse.FindRequest) ([]eclipse.Eclipse, error)
}

// EvalContext holds preloaded calendar data reused across day evaluations in a scan.
type EvalContext struct {
	Chaturmas      *ChaturmasBounds
	SutakIntervals []SutakInterval
}

type eclipseBSYearKey struct {
	bsYear   int
	lat      string
	lon      string
	tz       string
	ayanamsa ephemeris.Ayanamsa
}

func (s *Service) buildEvalContext(
	ctx context.Context,
	rule PurposeRule,
	loc domain.Location,
	rangeStart, rangeEnd time.Time,
	aya ephemeris.Ayanamsa,
) (*EvalContext, error) {
	ec := &EvalContext{}
	if rule.ForbidChaturmas && chaturmasScanNeeded(rangeStart, rangeEnd) {
		y, _, _ := rangeStart.Date()
		b, err := s.chaturmasBounds(ctx, ForRequest{Location: loc, Ayanamsa: aya}, y)
		if err != nil {
			return nil, err
		}
		ec.Chaturmas = &b
	}
	if rule.ForbidEclipseSutak && s.Eclipse != nil && s.BS != nil {
		bsYears, err := ResolveBSYears(s.BS, rangeStart, rangeEnd)
		if err != nil {
			return nil, err
		}
		var parts [][]SutakInterval
		for _, bsYear := range bsYears {
			iv, err := s.eclipseSutakForBSYear(ctx, bsYear, loc, aya)
			if err != nil {
				return nil, err
			}
			parts = append(parts, iv)
		}
		ec.SutakIntervals = MergeSutakIntervals(parts...)
	}
	return ec, nil
}

func (s *Service) eclipseSutakForBSYear(
	ctx context.Context,
	bsYear int,
	loc domain.Location,
	aya ephemeris.Ayanamsa,
) ([]SutakInterval, error) {
	key := eclipseBSYearKey{
		bsYear: bsYear,
		lat:    domain.FormatCoord3(loc.Latitude),
		lon:    domain.FormatCoord3(loc.Longitude),
		tz:     loc.Timezone, ayanamsa: aya,
	}
	s.cacheMu.Lock()
	if s.eclipseSutak != nil {
		if iv, ok := s.eclipseSutak[key]; ok {
			s.cacheMu.Unlock()
			return iv, nil
		}
	}
	s.cacheMu.Unlock()

	start, end, err := s.BS.YearADBounds(bsYear)
	if err != nil {
		return nil, err
	}
	from := start.Add(-sutakSolarLead)
	req := eclipse.FindRequest{
		From: from, To: end, Ayanamsa: aya, Location: &loc,
	}
	evs, err := s.Eclipse.Find(ctx, req)
	if err != nil {
		return nil, err
	}
	iv := SutakIntervalsFromEclipses(evs)

	s.cacheMu.Lock()
	if s.eclipseSutak == nil {
		s.eclipseSutak = make(map[eclipseBSYearKey][]SutakInterval)
	}
	capCache(s.eclipseSutak)
	s.eclipseSutak[key] = iv
	s.cacheMu.Unlock()
	return iv, nil
}
