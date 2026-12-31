package computecache

import (
	"context"
	"time"

	"github.com/shrimlum/panchang/internal/singleflight"
)

// CacheAside loads through store with per-key singleflight coalescing.
type CacheAside struct {
	Store          Store
	Codec          Codec
	TTL            time.Duration
	ComputeTimeout time.Duration
	group          singleflight.Group
}

// GetOrCompute returns cached bytes or calls compute, stores, and returns value.
func (c *CacheAside) GetOrCompute(ctx context.Context, key string, compute func(context.Context) ([]byte, error)) ([]byte, error) {
	if c == nil || c.Store == nil {
		b, err := compute(ctx)
		return b, err
	}
	if data, err := c.Store.Get(ctx, key); err == nil {
		return data, nil
	}
	// Any Get error (including transport) is treated as a miss: fail open.

	v, err, _ := c.group.Do(key, func() (any, error) {
		// Shared work must outlive the first caller; waiters still need the result.
		workCtx := context.WithoutCancel(ctx)
		if c.ComputeTimeout > 0 {
			var cancel context.CancelFunc
			workCtx, cancel = context.WithTimeout(workCtx, c.ComputeTimeout)
			defer cancel()
		}
		if data, err := c.Store.Get(workCtx, key); err == nil {
			return data, nil
		}
		b, err := compute(workCtx)
		if err != nil {
			return nil, err
		}
		if c.TTL > 0 {
			_ = c.Store.Set(workCtx, key, b, c.TTL)
		}
		return b, nil
	})
	if err != nil {
		return nil, err
	}
	return v.([]byte), nil
}
