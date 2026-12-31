package computecache_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/computecache"
	"github.com/shrimlum/panchang/internal/computecache/fake"
)

func TestCacheAsideHitMiss(t *testing.T) {
	store := fake.New()
	c := &computecache.CacheAside{Store: store, Codec: computecache.GobCodec{}, TTL: time.Minute}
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

func TestCacheAsideFirstCallerCancelDoesNotFailWaiter(t *testing.T) {
	store := fake.New()
	c := &computecache.CacheAside{Store: store, Codec: computecache.GobCodec{}, TTL: time.Minute}

	var startOnce sync.Once
	started := make(chan struct{})
	release := make(chan struct{})
	compute := func(ctx context.Context) ([]byte, error) {
		startOnce.Do(func() { close(started) })
		select {
		case <-release:
			return []byte("payload"), nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}

	ctx1, cancel1 := context.WithCancel(context.Background())
	err1 := make(chan error, 1)
	go func() {
		_, err := c.GetOrCompute(ctx1, "k", compute)
		err1 <- err
	}()
	<-started

	got := make(chan string, 1)
	err2 := make(chan error, 1)
	go func() {
		b, err := c.GetOrCompute(context.Background(), "k", compute)
		if err != nil {
			err2 <- err
			return
		}
		got <- string(b)
	}()
	time.Sleep(50 * time.Millisecond)
	cancel1()

	close(release)
	select {
	case err := <-err2:
		t.Fatalf("waiter failed: %v", err)
	case b := <-got:
		if b != "payload" {
			t.Fatalf("got %q", b)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout")
	}
	<-err1
}
