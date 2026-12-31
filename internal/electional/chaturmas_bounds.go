package electional

import (
	"context"
	"fmt"
	"time"

	"github.com/shrimlum/panchang/internal/domain"
)

const defaultScanTimeout = 90 * time.Second

func (s *Service) chaturmasBounds(ctx context.Context, req ForRequest, year int) (ChaturmasBounds, error) {
	key := chaturmasCacheKey{
		year:     year,
		lat:      domain.FormatCoord3(req.Location.Latitude),
		lon:      domain.FormatCoord3(req.Location.Longitude),
		tz:       req.Location.Timezone,
		ayanamsa: req.Ayanamsa,
	}
	s.cacheMu.Lock()
	if s.chaturmas != nil {
		if b, ok := s.chaturmas[key]; ok {
			s.cacheMu.Unlock()
			return b, nil
		}
	}
	s.cacheMu.Unlock()

	flightKey := fmt.Sprintf("%d:%s:%s:%s:%s", key.year, key.lat, key.lon, key.tz, key.ayanamsa.String())
	v, err, _ := s.flight.Do(flightKey, func() (any, error) {
		s.cacheMu.Lock()
		if s.chaturmas != nil {
			if b, ok := s.chaturmas[key]; ok {
				s.cacheMu.Unlock()
				return b, nil
			}
		}
		s.cacheMu.Unlock()
		// Callers share this scan, so it must outlive the one that started it.
		scanCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.scanTimeout())
		defer cancel()
		b, err := FindChaturmasBounds(scanCtx, s.Panchang, req.Location, year, req.Ayanamsa)
		if err != nil {
			return ChaturmasBounds{}, err
		}
		s.cacheMu.Lock()
		if s.chaturmas == nil {
			s.chaturmas = make(map[chaturmasCacheKey]ChaturmasBounds)
		}
		capCache(s.chaturmas)
		s.chaturmas[key] = b
		s.cacheMu.Unlock()
		return b, nil
	})
	if err != nil {
		return ChaturmasBounds{}, err
	}
	return v.(ChaturmasBounds), nil
}

func (s *Service) scanTimeout() time.Duration {
	if s.ScanTimeout > 0 {
		return s.ScanTimeout
	}
	return defaultScanTimeout
}
