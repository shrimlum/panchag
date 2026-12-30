package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/shrimlum/panchang/internal/api"
	"github.com/shrimlum/panchang/internal/ashtakavarga"
	"github.com/shrimlum/panchang/internal/auth"
	"github.com/shrimlum/panchang/internal/bs"
	"github.com/shrimlum/panchang/internal/eclipse"
	"github.com/shrimlum/panchang/internal/electional"
	"github.com/shrimlum/panchang/internal/ephemeris/fake"
	"github.com/shrimlum/panchang/internal/festival"
	"github.com/shrimlum/panchang/internal/kundali"
	"github.com/shrimlum/panchang/internal/match"
	"github.com/shrimlum/panchang/internal/muhurta"
	"github.com/shrimlum/panchang/internal/panchang"
	"github.com/shrimlum/panchang/internal/places"
	"github.com/shrimlum/panchang/internal/planets"
	"github.com/shrimlum/panchang/internal/rashifal"
	"github.com/shrimlum/panchang/internal/sankranti"
	"github.com/shrimlum/panchang/internal/season"
	"github.com/shrimlum/panchang/internal/shadbala"
)

func testServer(t *testing.T) *api.Server {
	t.Helper()
	return testServerWithEph(t, fake.New())
}

func testServerWithEph(t *testing.T, eph *fake.Ephemeris) *api.Server {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	repoRoot := filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
	festRoot := filepath.Join(repoRoot, "data", "festivals")
	col, err := festival.Load(festival.DefaultRulesPath(festRoot))
	if err != nil {
		t.Fatal(err)
	}
	ps := &panchang.Service{Eph: eph}
	sk := &sankranti.Service{Eph: eph}
	ps.Sankranti = sk
	bsSvc, err := bs.LoadDefault(repoRoot)
	if err != nil {
		t.Fatal(err)
	}
	electCat, err := electional.LoadTSV(filepath.Join(repoRoot, "data", "electional", "purposes.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	muhSvc := &muhurta.Service{Eph: eph}
	kundaliSvc := &kundali.Service{Eph: eph}
	placeSvc := &places.Service{
		Geocoder: places.FakeGeocoder{Results: []places.Place{{
			DisplayName: "New Delhi, India", Latitude: 28.6139, Longitude: 77.209,
			Timezone: "Asia/Kolkata", City: "New Delhi", Country: "India",
		}}},
		Timezone: places.StaticTimezone{Name: "Asia/Kolkata"},
	}
	return api.NewServer(api.Deps{
		Panchang:     ps,
		Festival:     &festival.Service{Rules: col, Panchang: ps},
		Muhurta:      muhSvc,
		Electional:   &electional.Service{Daily: muhSvc, Panchang: ps, Eph: eph, Catalog: electCat},
		Planets:      &planets.Service{Eph: eph, Sankranti: sk},
		Sankranti:    sk,
		BS:           bsSvc,
		Eclipse:      &eclipse.Service{Eph: eph},
		Kundali:      kundaliSvc,
		Shadbala:     &shadbala.Service{Eph: eph, Charts: kundaliSvc, Sankranti: sk},
		Ashtakavarga: &ashtakavarga.Service{Charts: kundaliSvc},
		Match:        &match.Service{Charts: kundaliSvc},
		Rashifal:     &rashifal.Service{Eph: eph},
		Season:       season.NewService(eph),
		Places:       placeSvc,
		Timezone:     placeSvc.Timezone,
	})
}

func TestHealth(t *testing.T) {
	srv := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatal(rr.Code)
	}
}

func TestPlacesSearch(t *testing.T) {
	srv := testServer(t)
	rr := connectJSON(t, srv.Mux, "/panchang.v1.PlacesService/Search", map[string]any{
		"q": "Delhi",
	})
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	results, ok := body["results"].([]any)
	if !ok || len(results) == 0 {
		t.Fatalf("%v", body)
	}
}

func TestPlacesSearchRequiresQuery(t *testing.T) {
	srv := testServer(t)
	rr := connectJSON(t, srv.Mux, "/panchang.v1.PlacesService/Search", map[string]any{})
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), "query required") {
		t.Fatalf("body=%s", rr.Body.String())
	}
}

func TestPlacesTimezone(t *testing.T) {
	srv := testServer(t)
	rr := connectJSON(t, srv.Mux, "/panchang.v1.PlacesService/LookupTimezone", map[string]any{
		"lat": 28.61,
		"lon": 77.21,
	})
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
}

func TestAuthRequiredOnV1(t *testing.T) {
	srv := testServer(t)
	h := auth.Middleware(denyAll{})(srv.Mux)

	rr := connectJSON(t, h, "/panchang.v1.PanchangService/GetDaily", map[string]any{})
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("code=%d", rr.Code)
	}

	live := httptest.NewRequest(http.MethodGet, "/live", nil)
	rr2 := httptest.NewRecorder()
	h.ServeHTTP(rr2, live)
	if rr2.Code != 200 {
		t.Fatalf("live code=%d", rr2.Code)
	}
}

type denyAll struct{}

func (denyAll) ValidateM2M(ctx context.Context, raw string) (auth.Claims, error) {
	return auth.Claims{}, auth.ErrInvalidToken
}
