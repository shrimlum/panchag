package api

import (
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/shrimlum/panchang/internal/auth"
)

const rateLimitMaxClients = 4096

type rateBucket struct {
	mu     sync.Mutex
	tokens float64
	last   time.Time
}

// rateLimitPerClient limits API RPC requests per client_id (or per IP when unauthenticated).
// perMin <= 0 disables. Runs after auth so ClaimsFromContext is populated when auth is on.
func rateLimitPerClient(perMin int) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if perMin <= 0 {
			return next
		}
		var mu sync.Mutex
		clients := map[string]*rateBucket{}
		rate := float64(perMin) / 60.0
		capacity := float64(perMin)

		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if isProbePath(r.URL.Path) || !isAPIPath(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}
			key := rateLimitKey(r)
			mu.Lock()
			b := clients[key]
			if b == nil {
				if len(clients) >= rateLimitMaxClients {
					evictOldestRateClient(clients)
				}
				b = &rateBucket{tokens: capacity, last: time.Now()}
				clients[key] = b
			}
			mu.Unlock()

			b.mu.Lock()
			now := time.Now()
			elapsed := now.Sub(b.last).Seconds()
			b.last = now
			b.tokens += elapsed * rate
			if b.tokens > capacity {
				b.tokens = capacity
			}
			allowed := b.tokens >= 1
			if allowed {
				b.tokens--
			}
			b.mu.Unlock()
			if !allowed {
				writeErr(w, http.StatusTooManyRequests, "rate limit exceeded")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func rateLimitKey(r *http.Request) string {
	if c, ok := auth.ClaimsFromContext(r.Context()); ok && c.ClientID != "" {
		return "c:" + c.ClientID
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	return "ip:" + host
}

func evictOldestRateClient(clients map[string]*rateBucket) {
	var oldestKey string
	var oldestTime time.Time
	first := true
	for k, b := range clients {
		b.mu.Lock()
		last := b.last
		b.mu.Unlock()
		if first || last.Before(oldestTime) {
			oldestKey = k
			oldestTime = last
			first = false
		}
	}
	if oldestKey != "" {
		delete(clients, oldestKey)
	}
}

func isAPIPath(path string) bool {
	return len(path) >= 13 && path[:13] == "/panchang.v1."
}
