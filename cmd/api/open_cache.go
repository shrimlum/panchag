package main

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/shrimlum/panchang/internal/cache"
	"github.com/shrimlum/panchang/internal/computecache"
	computecacheredis "github.com/shrimlum/panchang/internal/computecache/redis"
	"github.com/shrimlum/panchang/internal/config"
)

func openCache(cfg config.Config) *cache.TTL {
	if cfg.CacheTTL <= 0 {
		return nil
	}
	return cache.NewTTL(cfg.CacheTTL, cfg.CacheMaxEntries)
}

func openComputeCache(cfg config.Config, log *slog.Logger) (*computecache.CacheAside, *computecacheredis.Store, error) {
	if !cfg.ComputeCacheEnabled {
		return nil, nil, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), cfg.RedisDialTimeout)
	defer cancel()

	var store *computecacheredis.Store
	var err error
	if addrs := computecacheredis.ParseAddrs(cfg.RedisClusterAddrs); len(addrs) > 0 {
		store, err = computecacheredis.OpenCluster(ctx, addrs, cfg.RedisDialTimeout)
		if err != nil {
			return nil, nil, err
		}
		log.Info("compute cache", "backend", "redis-cluster", "nodes", len(addrs))
	} else if cfg.RedisURL != "" {
		store, err = computecacheredis.Open(ctx, cfg.RedisURL, cfg.RedisDialTimeout)
		if err != nil {
			return nil, nil, err
		}
		log.Info("compute cache", "backend", "redis")
	} else {
		return nil, nil, fmt.Errorf("compute cache enabled but REDIS_URL and REDIS_CLUSTER_ADDRS unset")
	}
	ttl := cfg.ComputeCacheTTL
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	computeTimeout := cfg.RequestTimeout
	if computeTimeout <= 0 {
		computeTimeout = 90 * time.Second
	}
	return &computecache.CacheAside{
		Store:          store,
		Codec:          computecache.GobCodec{},
		TTL:            ttl,
		ComputeTimeout: computeTimeout,
	}, store, nil
}
