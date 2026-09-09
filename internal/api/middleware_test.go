package api_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/api"
	"github.com/shrimlum/panchang/internal/auth"
	"github.com/shrimlum/panchang/internal/places"
)

type allowAll struct{}

func (allowAll) ValidateM2M(context.Context, string) (auth.Claims, error) {
	return auth.Claims{ClientID: "test-bff"}, nil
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
		rr := httptest.NewRecorder()
		srv.Handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/v1/license", nil))
		if rr.Code != http.StatusUnauthorized {
			t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
		}
	})
}

func TestHandlerStackAuthAllow(t *testing.T) {
	srv := testServerOpts(t, api.Options{Auth: allowAll{}, MaxRangeDays: 366})
	req := httptest.NewRequest(http.MethodGet, "/v1/license", nil)
	req.Header.Set("Authorization", "Bearer test-token")
	rr := httptest.NewRecorder()
	srv.Handler.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandlerMethodNotAllowed(t *testing.T) {
	srv := testServerOpts(t, api.Options{MaxRangeDays: 366}) // auth nil = open
	rr := httptest.NewRecorder()
	srv.Handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/v1/calendar/bs/month?year=2083&month=4", nil))
	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("code=%d want 405", rr.Code)
	}
}

func TestHandlerMaxInflight(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	geo := &blockingGeocoder{
		onEnter: func() {
			once.Do(func() { close(started) })
			<-release
		},
	}
	base := testServer(t)
	placeSvc := &places.Service{Geocoder: geo, Timezone: places.StaticTimezone{Name: "Asia/Kolkata"}}
	srv := api.NewServer(api.Deps{
		Panchang: base.Deps.Panchang, Festival: base.Deps.Festival,
		Muhurta: base.Deps.Muhurta, Electional: base.Deps.Electional, Planets: base.Deps.Planets,
		Sankranti: base.Deps.Sankranti, BS: base.Deps.BS,
		Eclipse: base.Deps.Eclipse, Kundali: base.Deps.Kundali,
		Shadbala: base.Deps.Shadbala, Rashifal: base.Deps.Rashifal, Season: base.Deps.Season,
		Places: placeSvc, Timezone: placeSvc.Timezone,
		Opts: api.Options{
			MaxInflight:  1,
			MaxRangeDays: 366,
			Logger:       slog.New(slog.NewTextHandler(io.Discard, nil)),
		},
	})

	done := make(chan int, 1)
	go func() {
		rr := httptest.NewRecorder()
		srv.Handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/v1/places/search?q=block", nil))
		done <- rr.Code
	}()

	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("first request did not enter geocoder")
	}

	rr2 := httptest.NewRecorder()
	srv.Handler.ServeHTTP(rr2, httptest.NewRequest(http.MethodGet, "/v1/places/search?q=other", nil))
	if rr2.Code != http.StatusServiceUnavailable {
		t.Fatalf("second code=%d body=%s want 503", rr2.Code, rr2.Body.String())
	}

	close(release)
	select {
	case code := <-done:
		if code != 200 {
			t.Fatalf("first finished code=%d", code)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("first request stuck")
	}
}

func TestHandlerMaxBodyBytes(t *testing.T) {
	srv := testServerOpts(t, api.Options{MaxBodyBytes: 64, MaxRangeDays: 366})
	huge := `{"lat":28.6,"lon":77.2,"tz":"Asia/Kolkata","birth_time":"1990-05-15T10:30:00Z","pad":"` + strings.Repeat("x", 200) + `"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/kundali", strings.NewReader(huge))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	srv.Handler.ServeHTTP(rr, req)
	if rr.Code == 200 {
		t.Fatalf("expected rejection for oversized body, got 200")
	}
}

type blockingGeocoder struct {
	onEnter func()
}

func (b *blockingGeocoder) Search(ctx context.Context, query string, limit int) ([]places.Place, error) {
	if b.onEnter != nil {
		b.onEnter()
	}
	return []places.Place{{
		DisplayName: "Blocked", Latitude: 1, Longitude: 2, Timezone: "UTC",
	}}, nil
}

// Ensure smoke uses Handler end-to-end against httptest.Server.
func TestSmokeHTTPServer(t *testing.T) {
	srv := testServerOpts(t, api.Options{
		Auth:         allowAll{},
		MaxRangeDays: 366,
		Ready:        func() error { return nil },
	})
	ts := httptest.NewServer(srv.Handler)
	t.Cleanup(ts.Close)
	client := ts.Client()

	live, err := client.Get(ts.URL + "/live")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = live.Body.Close() }()
	if live.StatusCode != 200 {
		t.Fatalf("live=%d", live.StatusCode)
	}

	ready, err := client.Get(ts.URL + "/ready")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ready.Body.Close() }()
	if ready.StatusCode != 200 {
		t.Fatalf("ready=%d", ready.StatusCode)
	}

	req, err := http.NewRequest(http.MethodGet, ts.URL+"/v1/calendar/bs/month?year=2083&month=4", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer smoke")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		t.Fatalf("bs/month code=%d body=%s", resp.StatusCode, body)
	}
	var month map[string]any
	if err := json.Unmarshal(body, &month); err != nil {
		t.Fatal(err)
	}
	if month["name_en"] != "Shrawan" || month["source"] != "civil" {
		t.Fatalf("month=%v", month)
	}
	days, ok := month["days"].([]any)
	if !ok || len(days) < 30 {
		t.Fatalf("days=%v", month["days"])
	}

	// Unauthenticated /v1 must fail through the real server stack.
	unauth, err := client.Get(ts.URL + "/v1/license")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = unauth.Body.Close() }()
	if unauth.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauth license=%d", unauth.StatusCode)
	}
}
