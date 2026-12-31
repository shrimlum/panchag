package cache

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCacheKeySortsQuery(t *testing.T) {
	r1 := httptest.NewRequest(http.MethodGet, "/v1/x?b=1&a=2", nil)
	r2 := httptest.NewRequest(http.MethodGet, "/v1/x?a=2&b=1", nil)
	if cacheKey(r1) != cacheKey(r2) {
		t.Fatalf("%q vs %q", cacheKey(r1), cacheKey(r2))
	}
	if cacheKey(r1) != "GET /v1/x?a=2&b=1" {
		t.Fatalf("got %q", cacheKey(r1))
	}
}

func TestCacheKeyEmptyQuery(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/v1/x", nil)
	if got := cacheKey(r); got != "GET /v1/x" {
		t.Fatalf("got %q", got)
	}
}
