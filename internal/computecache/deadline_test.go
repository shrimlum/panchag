package computecache_test

import (
	"context"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/computecache"
	"github.com/shrimlum/panchang/internal/computecache/fake"
)

func TestCacheAsideComputeHonorsDeadline(t *testing.T) {
	store := fake.New()
	c := &computecache.CacheAside{
		Store: store, Codec: computecache.GobCodec{}, TTL: time.Minute,
		ComputeTimeout: 30 * time.Millisecond,
	}
	_, err := c.GetOrCompute(context.Background(), "k", func(ctx context.Context) ([]byte, error) {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Second):
			return []byte("late"), nil
		}
	})
	if err == nil {
		t.Fatal("expected compute deadline")
	}
}
