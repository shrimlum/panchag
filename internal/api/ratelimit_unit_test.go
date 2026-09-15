package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestEvictOldestRateClient(t *testing.T) {
	t.Parallel()
	clients := map[string]*rateBucket{
		"old": {last: time.Now().Add(-time.Hour)},
		"new": {last: time.Now()},
	}
	evictOldestRateClient(clients)
	if _, ok := clients["old"]; ok {
		t.Fatal("expected old evicted")
	}
	if _, ok := clients["new"]; !ok {
		t.Fatal("expected new kept")
	}
}

func TestRateLimitKey(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodPost, "/panchang.v1.MetaService/GetLicense", nil)
	req.RemoteAddr = "10.0.0.1:99"
	if got := rateLimitKey(req); got != "ip:10.0.0.1:99" {
		t.Fatalf("%q", got)
	}
}
