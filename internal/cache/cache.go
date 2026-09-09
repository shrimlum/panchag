// Package cache provides a small in-memory TTL response cache for idempotent GET APIs.
package cache

import (
	"bytes"
	"net/http"
	"sync"
	"time"
)

type entry struct {
	status  int
	header  http.Header
	body    []byte
	expires time.Time
}

// TTL is a concurrent map keyed by method+URL.
type TTL struct {
	mu      sync.Mutex
	items   map[string]entry
	ttl     time.Duration
	maxSize int
}

// NewTTL constructs a cache. maxSize bounds entries (0 = 1024).
func NewTTL(ttl time.Duration, maxSize int) *TTL {
	if maxSize <= 0 {
		maxSize = 1024
	}
	if ttl <= 0 {
		ttl = time.Minute
	}
	return &TTL{items: make(map[string]entry), ttl: ttl, maxSize: maxSize}
}

// Middleware caches successful GET responses.
func (c *TTL) Middleware(next http.Handler) http.Handler {
	if c == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			next.ServeHTTP(w, r)
			return
		}
		key := cacheKey(r)
		if e, ok := c.get(key); ok {
			copyHeader(w.Header(), e.header)
			w.Header().Set("X-Cache", "HIT")
			w.WriteHeader(e.status)
			_, _ = w.Write(e.body)
			return
		}
		rec := &recorder{header: make(http.Header)}
		next.ServeHTTP(rec, r)
		copyHeader(w.Header(), rec.header)
		if rec.code >= 200 && rec.code < 300 && rec.code != 0 {
			c.put(key, entry{
				status:  rec.code,
				header:  cloneHeader(rec.header),
				body:    append([]byte(nil), rec.buf.Bytes()...),
				expires: time.Now().Add(c.ttl),
			})
			w.Header().Set("X-Cache", "MISS")
		}
		code := rec.code
		if code == 0 {
			code = http.StatusOK
		}
		w.WriteHeader(code)
		_, _ = w.Write(rec.buf.Bytes())
	})
}

// cacheKey normalizes GET cache keys so query parameter order does not matter.
func cacheKey(r *http.Request) string {
	path := r.URL.EscapedPath()
	if path == "" {
		path = "/"
	}
	q := r.URL.Query()
	if len(q) == 0 {
		return r.Method + " " + path
	}
	return r.Method + " " + path + "?" + q.Encode()
}

func (c *TTL) get(key string) (entry, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.items[key]
	if !ok || time.Now().After(e.expires) {
		if ok {
			delete(c.items, key)
		}
		return entry{}, false
	}
	return e, true
}

func (c *TTL) put(key string, e entry) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.items) >= c.maxSize {
		now := time.Now()
		for k, v := range c.items {
			if now.After(v.expires) {
				delete(c.items, k)
			}
			if len(c.items) < c.maxSize {
				break
			}
			delete(c.items, k)
			break
		}
	}
	c.items[key] = e
}

type recorder struct {
	header http.Header
	code   int
	buf    bytes.Buffer
}

func (r *recorder) Header() http.Header { return r.header }

func (r *recorder) WriteHeader(code int) {
	if r.code == 0 {
		r.code = code
	}
}

func (r *recorder) Write(b []byte) (int, error) {
	if r.code == 0 {
		r.code = http.StatusOK
	}
	return r.buf.Write(b)
}

func cloneHeader(h http.Header) http.Header {
	out := make(http.Header, len(h))
	copyHeader(out, h)
	return out
}

func copyHeader(dst, src http.Header) {
	for k, vs := range src {
		dst[k] = append([]string(nil), vs...)
	}
}
