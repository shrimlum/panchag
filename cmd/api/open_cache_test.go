package main

import (
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"

	"github.com/shrimlum/panchang/internal/config"
)

func TestOpenComputeCacheBoundsSharedWork(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	cfg := config.Config{
		ComputeCacheEnabled: true, RedisDialTimeout: time.Second,
		RedisURL: "redis://" + miniredis.RunT(t).Addr() + "/0",
	}
	for _, tc := range []struct{ request, want time.Duration }{
		{30 * time.Second, 30 * time.Second},
		{0, 90 * time.Second},
	} {
		cfg.RequestTimeout = tc.request
		c, store, err := openComputeCache(cfg, log)
		if err != nil {
			t.Fatal(err)
		}
		if c.ComputeTimeout != tc.want {
			t.Errorf("request timeout %v: compute timeout=%v want %v", tc.request, c.ComputeTimeout, tc.want)
		}
		_ = store.Close()
	}
}
