package redis

import (
	"context"
	"errors"
	"strings"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"github.com/shrimlum/panchang/internal/computecache"
)

// Store implements computecache.Store with go-redis (standalone or cluster).
type Store struct {
	client  goredis.Cmdable
	closeFn func() error
}

// Open connects to Redis using a single URL (standalone or sentinel URL).
func Open(ctx context.Context, url string, dialTimeout time.Duration) (*Store, error) {
	if url == "" {
		return nil, errors.New("redis: empty url")
	}
	opts, err := goredis.ParseURL(url)
	if err != nil {
		return nil, err
	}
	if dialTimeout > 0 {
		opts.DialTimeout = dialTimeout
	}
	c := goredis.NewClient(opts)
	if err := c.Ping(ctx).Err(); err != nil {
		_ = c.Close()
		return nil, err
	}
	return &Store{client: c, closeFn: c.Close}, nil
}

// OpenCluster connects to a Redis cluster (2+ nodes).
func OpenCluster(ctx context.Context, addrs []string, dialTimeout time.Duration) (*Store, error) {
	if len(addrs) == 0 {
		return nil, errors.New("redis: empty cluster addrs")
	}
	opts := &goredis.ClusterOptions{Addrs: addrs}
	if dialTimeout > 0 {
		opts.DialTimeout = dialTimeout
	}
	c := goredis.NewClusterClient(opts)
	if err := c.Ping(ctx).Err(); err != nil {
		_ = c.Close()
		return nil, err
	}
	return &Store{client: c, closeFn: c.Close}, nil
}

// Close releases the client.
func (s *Store) Close() error {
	if s == nil || s.closeFn == nil {
		return nil
	}
	return s.closeFn()
}

func (s *Store) Get(ctx context.Context, key string) ([]byte, error) {
	data, err := s.client.Get(ctx, key).Bytes()
	if errors.Is(err, goredis.Nil) {
		return nil, computecache.ErrNotFound
	}
	return data, err
}

func (s *Store) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	return s.client.Set(ctx, key, value, ttl).Err()
}

// ParseAddrs splits comma-separated host:port addresses.
func ParseAddrs(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
