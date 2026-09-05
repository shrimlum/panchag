package computecache

import (
	"context"
	"errors"
	"time"

	"github.com/shrimlum/panchang/internal/singleflight"
)

// CacheAside loads through store with per-key singleflight coalescing.
type CacheAside struct {
	Store Store
	Codec Codec
	TTL   time.Duration
	group singleflight.Group
}

// GetOrCompute returns cached bytes or calls compute, stores, and returns value.
func (c *CacheAside) GetOrCompute(ctx context.Context, key string, compute func(context.Context) ([]byte, error)) ([]byte, error) {
	if c == nil || c.Store == nil {
		b, err := compute(ctx)
		return b, err
	}
	if data, err := c.Store.Get(ctx, key); err == nil {
		return data, nil
	} else if !errors.Is(err, ErrNotFound) {
		return nil, err
	}

	v, err, _ := c.group.Do(key, func() (any, error) {
		if data, err := c.Store.Get(ctx, key); err == nil {
			return data, nil
		} else if err != nil && !errors.Is(err, ErrNotFound) {
			return nil, err
		}
		b, err := compute(ctx)
		if err != nil {
			return nil, err
		}
		if c.TTL > 0 {
			_ = c.Store.Set(ctx, key, b, c.TTL)
		}
		return b, nil
	})
	if err != nil {
		return nil, err
	}
	return v.([]byte), nil
}
