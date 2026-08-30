package computecache

import (
	"context"
	"errors"
	"time"
)

// ErrNotFound means the key is absent or expired.
var ErrNotFound = errors.New("computecache: not found")

// Store persists opaque cache blobs.
type Store interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
}
