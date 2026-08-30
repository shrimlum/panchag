package computecache_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/computecache"
	"github.com/shrimlum/panchang/internal/computecache/fake"
)

func TestCacheAsideHitMiss(t *testing.T) {
	store := fake.New()
	c := &computecache.CacheAside{Store: store, Codec: computecache.MsgpackCodec{}, TTL: time.Minute}
	var calls int32
	compute := func(context.Context) ([]byte, error) {
		atomic.AddInt32(&calls, 1)
		return []byte("payload"), nil
	}
	b1, err := c.GetOrCompute(context.Background(), "k", compute)
	if err != nil || string(b1) != "payload" {
		t.Fatalf("first: %v %q", err, b1)
	}
	b2, err := c.GetOrCompute(context.Background(), "k", compute)
	if err != nil || string(b2) != "payload" {
		t.Fatalf("second: %v %q", err, b2)
	}
	if atomic.LoadInt32(&calls) != 1 {
		t.Fatalf("calls=%d want 1", calls)
	}
}

func TestPanchangDailyKeyStable(t *testing.T) {
	// covered in panchang package tests
}
