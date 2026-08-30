package panchang

import (
	"context"
	"fmt"

	"github.com/shrimlum/panchang/internal/computecache"
)

// CachedService decorates Service with Redis-backed daily caching.
type CachedService struct {
	*Service
	Cache *computecache.CacheAside
	Codec computecache.Codec
}

// Daily returns a cached daily panchang when available.
func (s *CachedService) Daily(ctx context.Context, req DailyRequest) (*DailyResult, error) {
	if s == nil || s.Service == nil {
		return nil, fmt.Errorf("panchang: nil service")
	}
	if s.Cache == nil || s.Cache.Store == nil {
		return s.Service.Daily(ctx, req)
	}
	codec := s.Codec
	if codec == nil {
		codec = computecache.MsgpackCodec{}
	}
	key := DailyCacheKey(req)
	meta := DailyMeta{Date: req.Date, Location: req.Location, Ayanamsa: req.Ayanamsa}

	data, err := s.Cache.GetOrCompute(ctx, key, func(ctx context.Context) ([]byte, error) {
		res, err := s.Service.Daily(ctx, req)
		if err != nil {
			return nil, err
		}
		blob := PackDailyBlob(res)
		return codec.Marshal(blob)
	})
	if err != nil {
		return nil, err
	}
	var blob DailyBlob
	if err := codec.Unmarshal(data, &blob); err != nil {
		return s.Service.Daily(ctx, req)
	}
	if res := HydrateDailyBlob(blob, meta); res != nil {
		return res, nil
	}
	return s.Service.Daily(ctx, req)
}
