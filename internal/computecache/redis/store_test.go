package redis_test

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/shrimlum/panchang/internal/computecache/redis"
)

func TestRedisStoreRoundTrip(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatal(err)
	}
	defer mr.Close()
	ctx := context.Background()
	s, err := redis.Open(ctx, "redis://"+mr.Addr()+"/0", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	if err := s.Set(ctx, "k", []byte("v"), time.Minute); err != nil {
		t.Fatal(err)
	}
	b, err := s.Get(ctx, "k")
	if err != nil || string(b) != "v" {
		t.Fatalf("got %q err=%v", b, err)
	}
}
