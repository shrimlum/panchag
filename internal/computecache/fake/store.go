package fake

import (
	"context"
	"sync"
	"time"

	"github.com/shrimlum/panchang/internal/computecache"
)

type entry struct {
	value   []byte
	expires time.Time
}

// Store is an in-memory Store for tests.
type Store struct {
	mu    sync.Mutex
	items map[string]entry
}

// New returns an empty fake store.
func New() *Store {
	return &Store{items: make(map[string]entry)}
}

func (s *Store) Get(_ context.Context, key string) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.items[key]
	if !ok || time.Now().After(e.expires) {
		if ok {
			delete(s.items, key)
		}
		return nil, computecache.ErrNotFound
	}
	out := make([]byte, len(e.value))
	copy(out, e.value)
	return out, nil
}

func (s *Store) Set(_ context.Context, key string, value []byte, ttl time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := make([]byte, len(value))
	copy(cp, value)
	exp := time.Now().Add(ttl)
	if ttl <= 0 {
		exp = time.Now().Add(24 * time.Hour)
	}
	s.items[key] = entry{value: cp, expires: exp}
	return nil
}
