package cache_test

import (
	"net/http"
	httptest "net/http/httptest"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/cache"
)

func TestTTLHit(t *testing.T) {
	c := cache.NewTTL(time.Minute, 16)
	n := 0
	h := c.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	req := httptest.NewRequest(http.MethodGet, "/v1/x?a=1", nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if n != 1 || rr.Header().Get("X-Cache") != "MISS" {
		t.Fatalf("n=%d cache=%s", n, rr.Header().Get("X-Cache"))
	}
	rr2 := httptest.NewRecorder()
	h.ServeHTTP(rr2, req)
	if n != 1 || rr2.Header().Get("X-Cache") != "HIT" {
		t.Fatalf("n=%d cache=%s body=%s", n, rr2.Header().Get("X-Cache"), rr2.Body.String())
	}
}
