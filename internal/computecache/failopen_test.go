package computecache_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/computecache"
)

type errStore struct {
	getErr error
	setErr error
	stored []byte
}

func (s *errStore) Get(context.Context, string) ([]byte, error) {
	if s.getErr != nil {
		return nil, s.getErr
	}
	if s.stored != nil {
		return append([]byte(nil), s.stored...), nil
	}
	return nil, computecache.ErrNotFound
}

func (s *errStore) Set(_ context.Context, _ string, value []byte, _ time.Duration) error {
	if s.setErr != nil {
		return s.setErr
	}
	s.stored = append([]byte(nil), value...)
	return nil
}

func TestGetOrComputeFailOpenOnStoreGetError(t *testing.T) {
	store := &errStore{getErr: errors.New("redis dial timeout")}
	c := &computecache.CacheAside{Store: store, TTL: time.Minute}
	var calls int32
	b, err := c.GetOrCompute(context.Background(), "k", func(context.Context) ([]byte, error) {
		atomic.AddInt32(&calls, 1)
		return []byte("computed"), nil
	})
	if err != nil {
		t.Fatalf("want fail-open success, got %v", err)
	}
	if string(b) != "computed" {
		t.Fatalf("got %q", b)
	}
	if atomic.LoadInt32(&calls) != 1 {
		t.Fatalf("calls=%d", calls)
	}
}

func TestGetOrComputeIgnoresSetError(t *testing.T) {
	store := &errStore{setErr: errors.New("redis write failed")}
	c := &computecache.CacheAside{Store: store, TTL: time.Minute}
	b, err := c.GetOrCompute(context.Background(), "k", func(context.Context) ([]byte, error) {
		return []byte("ok"), nil
	})
	if err != nil || string(b) != "ok" {
		t.Fatalf("got %q err=%v", b, err)
	}
}
