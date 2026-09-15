package api_test

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/shrimlum/panchang/internal/api"
	"github.com/shrimlum/panchang/internal/auth"
)

func TestRateLimitPerClient(t *testing.T) {
	srv := testServerOpts(t, api.Options{
		Auth:            allowAll{},
		RateLimitPerMin: 2,
		MaxRangeDays:    366,
		Logger:          slog.New(slog.NewTextHandler(io.Discard, nil)),
	})

	do := func() int {
		rr := connectJSONAuth(t, srv.Handler, "/panchang.v1.MetaService/GetLicense", map[string]any{}, "Bearer tok")
		return rr.Code
	}
	if code := do(); code != 200 {
		t.Fatalf("1st=%d", code)
	}
	if code := do(); code != 200 {
		t.Fatalf("2nd=%d", code)
	}
	if code := do(); code != http.StatusTooManyRequests {
		t.Fatalf("3rd=%d want 429", code)
	}
}

func TestRateLimitUsesIPWhenUnauthenticated(t *testing.T) {
	srv := testServerOpts(t, api.Options{
		Auth:            nil, // AUTH_DISABLED style
		RateLimitPerMin: 2,
		MaxRangeDays:    366,
		Logger:          slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	do := func() int {
		req := httptest.NewRequest(http.MethodPost, "/panchang.v1.MetaService/GetLicense", bytes.NewReader([]byte("{}")))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = "203.0.113.10:1234"
		rr := httptest.NewRecorder()
		srv.Handler.ServeHTTP(rr, req)
		return rr.Code
	}
	if code := do(); code != 200 {
		t.Fatalf("1st=%d", code)
	}
	if code := do(); code != 200 {
		t.Fatalf("2nd=%d", code)
	}
	if code := do(); code != http.StatusTooManyRequests {
		t.Fatalf("3rd=%d want 429", code)
	}
}

type fixedClient struct{ id string }

func (f fixedClient) ValidateM2M(ctx context.Context, rawToken string) (auth.Claims, error) {
	return auth.Claims{ClientID: f.id}, nil
}
