package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/shrimlum/panchang/internal/api"
	"github.com/shrimlum/panchang/internal/auth"
)

type allowAll struct{}

func (allowAll) ValidateM2M(context.Context, string) (auth.Claims, error) {
	return auth.Claims{ClientID: "test-client"}, nil
}

func testServerOpts(t *testing.T, opts api.Options) *api.Server {
	t.Helper()
	if opts.Logger == nil {
		opts.Logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	srv := testServer(t)
	// Rebuild with same deps but custom options (NewServer copies Opts from Deps).
	return api.NewServer(api.Deps{
		Panchang:     srv.Deps.Panchang,
		Festival:     srv.Deps.Festival,
		Muhurta:      srv.Deps.Muhurta,
		Electional:   srv.Deps.Electional,
		Planets:      srv.Deps.Planets,
		Sankranti:    srv.Deps.Sankranti,
		BS:           srv.Deps.BS,
		Eclipse:      srv.Deps.Eclipse,
		Kundali:      srv.Deps.Kundali,
		Places:       srv.Deps.Places,
		Timezone:     srv.Deps.Timezone,
		Shadbala:     srv.Deps.Shadbala,
		Ashtakavarga: srv.Deps.Ashtakavarga,
		Match:        srv.Deps.Match,
		Rashifal:     srv.Deps.Rashifal,
		Season:       srv.Deps.Season,
		Cache:        srv.Deps.Cache,
		Opts:         opts,
	})
}

func connectJSONAuth(t *testing.T, h http.Handler, procedure string, body any, authHeader string) *httptest.ResponseRecorder {
	t.Helper()
	var r io.Reader
	switch v := body.(type) {
	case nil:
		r = bytes.NewReader([]byte("{}"))
	case string:
		r = bytes.NewReader([]byte(v))
	case []byte:
		r = bytes.NewReader(v)
	default:
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		r = bytes.NewReader(b)
	}
	req := httptest.NewRequest(http.MethodPost, procedure, r)
	req.Header.Set("Content-Type", "application/json")
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

func TestHandlerStackAuth(t *testing.T) {
	srv := testServerOpts(t, api.Options{Auth: denyAll{}, MaxRangeDays: 366})

	t.Run("probe_public", func(t *testing.T) {
		for _, path := range []string{"/live", "/ready", "/health"} {
			rr := httptest.NewRecorder()
			srv.Handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, path, nil))
			if rr.Code != 200 {
				t.Fatalf("%s code=%d", path, rr.Code)
			}
		}
	})
	t.Run("v1_unauthorized", func(t *testing.T) {
		rr := connectJSON(t, srv.Handler, "/panchang.v1.PanchangService/GetDaily", map[string]any{})
		if rr.Code != http.StatusUnauthorized {
			t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
		}
	})
	t.Run("license_public", func(t *testing.T) {
		rr := connectJSON(t, srv.Handler, "/panchang.v1.MetaService/GetLicense", map[string]any{})
		if rr.Code != http.StatusOK {
			t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
		}
	})
}

func TestHandlerStackAuthAllow(t *testing.T) {
	srv := testServerOpts(t, api.Options{Auth: allowAll{}, MaxRangeDays: 366})
	rr := connectJSONAuth(t, srv.Handler, "/panchang.v1.MetaService/GetLicense", map[string]any{}, "Bearer test-token")
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandlerMethodNotAllowed(t *testing.T) {
	srv := testServerOpts(t, api.Options{MaxRangeDays: 366}) // auth nil = open
	rr := httptest.NewRecorder()
	srv.Handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/panchang.v1.CalendarService/BsMonth", nil))
	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("code=%d want 405", rr.Code)
	}
}

func TestHandlerMaxBodyBytes(t *testing.T) {
	srv := testServerOpts(t, api.Options{MaxBodyBytes: 64, MaxRangeDays: 366})
	huge := `{"lat":28.6,"lon":77.2,"tz":"Asia/Kolkata","birth_time":"1990-05-15T10:30:00Z","pad":"` + strings.Repeat("x", 200) + `"}`
	rr := connectJSON(t, srv.Handler, "/panchang.v1.ChartService/CastKundali", huge)
	if rr.Code == 200 {
		t.Fatalf("expected rejection for oversized body, got 200")
	}
}
