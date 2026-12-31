package api

import (
	"context"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/shrimlum/panchang/internal/auth"
)

// Options configures HTTP cross-cutting policy (injected from process config).
type Options struct {
	MaxBodyBytes     int64
	MaxInflight      int
	MaxRangeDays     int
	RequestTimeout   time.Duration
	RateLimitPerMin  int           // per client_id; 0 disables
	Auth             auth.Validator // nil skips M2M checks (tests / AUTH_DISABLED)
	Ready            func() error   // nil → always ready
	Logger           *slog.Logger
	OTelEnabled      bool
}

func (s *Server) wrap(h http.Handler) http.Handler {
	o := s.Opts
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	out := h
	out = limitBody(o.MaxBodyBytes)(out)
	out = requestTimeout(o.RequestTimeout)(out)
	out = accessLog(o.Logger)(out)
	out = rateLimitPerClient(o.RateLimitPerMin)(out)
	// Auth before inflight so unauthenticated traffic does not consume compute slots.
	out = maxInflight(o.MaxInflight)(out)
	out = auth.Middleware(o.Auth)(out)
	out = maybeInstrumentHTTP(out, o.OTelEnabled)
	return out
}

func isProbePath(path string) bool {
	switch path {
	case "/live", "/ready", "/health":
		return true
	default:
		return false
	}
}

func limitBody(max int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if max <= 0 {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Body != nil && (r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch) {
				r.Body = http.MaxBytesReader(w, r.Body, max)
			}
			next.ServeHTTP(w, r)
		})
	}
}

func requestTimeout(d time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if d <= 0 {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), d)
			defer cancel()
			http.TimeoutHandler(next, d, `{"error":"request timeout"}`).ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func maxInflight(n int) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if n <= 0 {
			return next
		}
		sem := make(chan struct{}, n)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Public paths skip auth, so they must not hold slots that callers need.
			if auth.IsPublicPath(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
				next.ServeHTTP(w, r)
			default:
				writeErr(w, http.StatusServiceUnavailable, "server busy")
			}
		})
	}
}

type statusWriter struct {
	http.ResponseWriter
	code int
	mu   sync.Mutex
}

func (w *statusWriter) WriteHeader(code int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.code == 0 {
		w.code = code
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	w.mu.Lock()
	if w.code == 0 {
		w.code = http.StatusOK
	}
	w.mu.Unlock()
	return w.ResponseWriter.Write(b)
}

func accessLog(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			sw := &statusWriter{ResponseWriter: w}
			next.ServeHTTP(sw, r)
			code := sw.code
			if code == 0 {
				code = http.StatusOK
			}
			attrs := []any{
				"method", r.Method,
				"path", r.URL.Path,
				"status", code,
				"latency_ms", time.Since(start).Milliseconds(),
			}
			if c, ok := auth.ClaimsFromContext(r.Context()); ok {
				attrs = append(attrs, "client_id", c.ClientID)
			}
			log.Info("request", attrs...)
		})
	}
}
