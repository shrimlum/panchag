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
	"time"

	"github.com/shrimlum/panchang/internal/api"
	"github.com/shrimlum/panchang/internal/ashtakavarga"
	"github.com/shrimlum/panchang/internal/auth"
	"github.com/shrimlum/panchang/internal/bs"
	"github.com/shrimlum/panchang/internal/eclipse"
	"github.com/shrimlum/panchang/internal/electional"
	"github.com/shrimlum/panchang/internal/ephemeris"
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
		Panchang:   ps,
		Festival:   &festival.Service{Rules: col, Panchang: ps},
		Muhurta:    muhSvc,
		Electional: &electional.Service{Daily: muhSvc, Panchang: ps, Eph: eph, Catalog: electCat},
		Planets:    &planets.Service{Eph: eph, Sankranti: sk},
		Sankranti:  sk,
		BS:         bsSvc,
		Eclipse:    &eclipse.Service{Eph: eph},
		Kundali:      kundaliSvc,
		Shadbala:     &shadbala.Service{Eph: eph, Charts: kundaliSvc},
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

func TestDailyPanchang(t *testing.T) {
	srv := testServer(t)
	req := httptest.NewRequest(http.MethodGet,
		"/v1/panchang/daily?lat=28.61&lon=77.21&tz=Asia/Kolkata&date=2026-08-05", nil)
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
}

func TestFestivalsDay(t *testing.T) {
	fe := fake.New()
	fe.SunLon0 = 0
	fe.MoonLon0 = 126 // Shukla Ekadashi
	fe.SunSpeed = 0
	fe.MoonSpeed = 0
	srv := testServerWithEph(t, fe)
	req := httptest.NewRequest(http.MethodGet,
		"/v1/festivals?lat=28.61&lon=77.21&tz=Asia/Kolkata&date=2026-08-05", nil)
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	var body struct {
		Date      string `json:"date"`
		Festivals []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
			Anga string `json:"matched_anga"`
		} `json:"festivals"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Date != "2026-08-05" {
		t.Fatalf("date=%s", body.Date)
	}
	found := false
	for _, f := range body.Festivals {
		if f.ID == "ekadashi-shukla" && strings.Contains(f.Name, "Ekadashi") && f.Anga == "tithi" {
			found = true
		}
	}
	if !found {
		t.Fatalf("festivals=%+v", body.Festivals)
	}
}

func TestFestivalsMonth(t *testing.T) {
	fe := fake.New()
	fe.SunLon0 = 0
	fe.MoonLon0 = 126
	fe.SunSpeed = 0
	fe.MoonSpeed = 0
	srv := testServerWithEph(t, fe)
	req := httptest.NewRequest(http.MethodGet,
		"/v1/festivals/month?lat=28.61&lon=77.21&tz=Asia/Kolkata&year=2026&month=8", nil)
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	var body struct {
		Year  int `json:"year"`
		Month int `json:"month"`
		Days  []struct {
			Date      string `json:"date"`
			Festivals []struct {
				ID string `json:"id"`
			} `json:"festivals"`
		} `json:"days"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Year != 2026 || body.Month != 8 || len(body.Days) != 31 {
		t.Fatalf("year=%d month=%d days=%d", body.Year, body.Month, len(body.Days))
	}
	if body.Days[0].Date != "2026-08-01" {
		t.Fatalf("first day=%s", body.Days[0].Date)
	}
	hits := 0
	for _, d := range body.Days {
		for _, f := range d.Festivals {
			if f.ID == "ekadashi-shukla" {
				hits++
			}
		}
	}
	if hits != 31 {
		t.Fatalf("ekadashi hits=%d", hits)
	}
}

func TestMuhurtaDaily(t *testing.T) {
	srv := testServer(t)
	req := httptest.NewRequest(http.MethodGet,
		"/v1/muhurta/daily?lat=28.61&lon=77.21&tz=Asia/Kolkata&date=2026-08-05", nil)
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	var body struct {
		Choghadiya any `json:"choghadiya"`
		Hora       any `json:"hora"`
		Core       []struct {
			Name string `json:"name"`
		} `json:"core"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Choghadiya == nil || body.Hora == nil {
		t.Fatalf("%+v", body)
	}
	found := false
	for _, w := range body.Core {
		if w.Name == "Nishita" {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing Nishita in core %+v", body.Core)
	}
}

func TestMuhurtaFor(t *testing.T) {
	srv := testServer(t)
	req := httptest.NewRequest(http.MethodGet,
		"/v1/muhurta/for?lat=27.71&lon=85.32&tz=Asia/Kathmandu&date=2026-08-15&purpose=buy_vehicle", nil)
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	var body struct {
		Purpose     string   `json:"purpose"`
		Eligible    bool     `json:"eligible"`
		GateReasons []string `json:"gate_reasons"`
		Windows     []struct {
			Score int `json:"score"`
		} `json:"windows"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Purpose != "buy_vehicle" {
		t.Fatalf("purpose=%q", body.Purpose)
	}
	if !body.Eligible {
		t.Fatalf("eligible=false reasons=%v", body.GateReasons)
	}
	if len(body.Windows) == 0 {
		t.Fatal("expected windows")
	}
}

func TestMuhurtaForRemovedPurposeUnknown(t *testing.T) {
	srv := testServer(t)
	req := httptest.NewRequest(http.MethodGet,
		"/v1/muhurta/for?lat=28.61&lon=77.21&tz=Asia/Kolkata&date=2026-08-05&purpose=medical", nil)
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
	if rr.Code != 400 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
}

func TestMuhurtaForStartPoojaRitual(t *testing.T) {
	srv := testServer(t)
	req := httptest.NewRequest(http.MethodGet,
		"/v1/muhurta/for?lat=28.61&lon=77.21&tz=Asia/Kolkata&date=2026-08-05&purpose=start_pooja", nil)
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	var body struct {
		Purpose string `json:"purpose"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Purpose != "start_pooja" {
		t.Fatalf("purpose=%q", body.Purpose)
	}
}

func TestMuhurtaForNamkaranRequiresBirthDate(t *testing.T) {
	srv := testServer(t)
	req := httptest.NewRequest(http.MethodGet,
		"/v1/muhurta/for?lat=27.71&lon=85.32&tz=Asia/Kathmandu&date=2026-08-11&purpose=namkaran", nil)
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
	if rr.Code != 400 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
}

func TestMuhurtaPurposes(t *testing.T) {
	srv := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/v1/muhurta/purposes", nil)
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	var body struct {
		Purposes []struct {
			ID string `json:"id"`
		} `json:"purposes"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Purposes) != 19 {
		t.Fatalf("purposes=%d want 19", len(body.Purposes))
	}
	found := false
	for _, p := range body.Purposes {
		if p.ID == "namkaran" {
			found = true
		}
	}
	if !found {
		t.Fatal("missing namkaran")
	}
}

func TestMuhurtaForBestTimes(t *testing.T) {
	srv := testServer(t)
	req := httptest.NewRequest(http.MethodGet,
		"/v1/muhurta/for?lat=27.71&lon=85.32&tz=Asia/Kathmandu&date=2026-08-15&purpose=buy_vehicle&limit=5", nil)
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	var body struct {
		BestTimes []struct {
			Score int `json:"score"`
		} `json:"best_times"`
		Windows []struct{} `json:"windows"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.BestTimes) == 0 {
		t.Fatal("expected best_times")
	}
	if len(body.BestTimes) > 3 {
		t.Fatalf("best_times=%d", len(body.BestTimes))
	}
}

func TestMuhurtaMonthMarriage(t *testing.T) {
	srv := testServer(t)
	req := httptest.NewRequest(http.MethodGet,
		"/v1/muhurta/month?lat=28.61&lon=77.21&tz=Asia/Kolkata&year=2026&month=2&purpose=marriage&limit=3", nil)
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	var body struct {
		Purpose string `json:"purpose"`
		Days    []struct {
			Date string `json:"date"`
		} `json:"days"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Purpose != "marriage" {
		t.Fatalf("purpose=%q", body.Purpose)
	}
}

func TestMuhurtaMonthRejectsTravel(t *testing.T) {
	srv := testServer(t)
	req := httptest.NewRequest(http.MethodGet,
		"/v1/muhurta/month?lat=28.61&lon=77.21&tz=Asia/Kolkata&year=2026&month=2&purpose=travel", nil)
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
	if rr.Code != 400 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
}

func TestMuhurtaDailyHighlights(t *testing.T) {
	srv := testServer(t)
	req := httptest.NewRequest(http.MethodGet,
		"/v1/muhurta/daily?lat=27.71&lon=85.32&tz=Asia/Kathmandu&date=2026-08-15", nil)
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	var body struct {
		Highlights struct {
			Auspicious  []struct {
				Name string `json:"name"`
			} `json:"auspicious"`
			GoodWindows []struct {
				Choghadiya string `json:"choghadiya"`
				Score      int    `json:"score"`
			} `json:"good_windows"`
		} `json:"highlights"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Highlights.Auspicious) == 0 {
		t.Fatal("expected highlights")
	}
	if len(body.Highlights.GoodWindows) == 0 {
		t.Fatal("expected good_windows")
	}
}

func TestEclipsesGlobal(t *testing.T) {
	srv := testServer(t)
	req := httptest.NewRequest(http.MethodGet,
		"/v1/eclipses?from=2026-01-01&to=2026-12-31", nil)
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	var body struct {
		From     string `json:"from"`
		Eclipses []struct {
			Kind     string `json:"kind"`
			Type     string `json:"type"`
			PeakTime string `json:"peak_time"`
			Source   string `json:"source"`
			MoonSign *struct {
				Number int    `json:"number"`
				Name   string `json:"name"`
			} `json:"moon_sign"`
			Viewing *struct {
				Scheme  string `json:"scheme"`
				Allowed bool   `json:"allowed"`
			} `json:"viewing"`
			RashiImpacts *struct {
				Signs []any `json:"signs"`
			} `json:"rashi_impacts"`
		} `json:"eclipses"`
		Location any `json:"location"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.From != "2026-01-01" || body.Location != nil {
		t.Fatalf("%+v", body)
	}
	for _, e := range body.Eclipses {
		if e.MoonSign == nil || e.MoonSign.Number < 1 {
			t.Fatalf("moon_sign missing: %+v", e)
		}
		if e.Viewing == nil || e.Viewing.Scheme == "" {
			t.Fatalf("viewing missing: %+v", e)
		}
		if e.RashiImpacts == nil || len(e.RashiImpacts.Signs) != 12 {
			t.Fatalf("rashi_impacts missing: %+v", e)
		}
	}
}

func TestEclipsesWithLocation(t *testing.T) {
	srv := testServer(t)
	req := httptest.NewRequest(http.MethodGet,
		"/v1/eclipses?from=2026-01-01&to=2026-12-31&lat=28.61&lon=77.21&tz=Asia/Kolkata", nil)
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	var body struct {
		Location map[string]any `json:"location"`
		Eclipses []any          `json:"eclipses"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Location == nil {
		t.Fatal("expected location in response")
	}
}

func TestFestivalsDayAnnual(t *testing.T) {
	// Frozen longitudes: classical amanta falls back to sun-sign proxy.
	// Sun in Cancer (sign 4) → Shravana (5); elong 270° → Krishna Ashtami.
	fe := fake.New()
	fe.SunLon0 = 100
	fe.MoonLon0 = 10 // Norm360(10-100)=270 → tithi 23
	fe.SunSpeed = 0
	fe.MoonSpeed = 0
	srv := testServerWithEph(t, fe)
	req := httptest.NewRequest(http.MethodGet,
		"/v1/festivals?lat=28.61&lon=77.21&tz=Asia/Kolkata&date=2026-09-04", nil)
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	var body struct {
		Festivals []struct {
			ID string `json:"id"`
		} `json:"festivals"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, f := range body.Festivals {
		if f.ID == "krishna-janmashtami" {
			found = true
		}
	}
	if !found {
		t.Fatalf("festivals=%+v", body.Festivals)
	}
}

func TestEvents(t *testing.T) {
	srv := testServer(t)
	req := httptest.NewRequest(http.MethodGet,
		"/v1/events?from=2026-08-01&to=2026-08-20", nil)
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
}

func TestSankrantiAPI(t *testing.T) {
	srv := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/v1/sankranti?from=2026-08-01", nil)
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["into_sign"] == nil || body["primary_name"] == nil {
		t.Fatalf("body=%v", body)
	}
}

func TestAdToBS(t *testing.T) {
	srv := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/v1/calendar/ad-to-bs?date=2024-01-27", nil)
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	var body struct {
		AD string  `json:"ad"`
		BS bs.Date `json:"bs"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.BS.Year < 2080 || body.BS.Month < 1 {
		t.Fatalf("bs=%+v", body.BS)
	}
	if body.BS.Scheme != bs.SchemeCivil {
		t.Fatalf("expected civil scheme, got %q", body.BS.Scheme)
	}
	// Round-trip via bs-to-ad
	req2 := httptest.NewRequest(http.MethodGet,
		"/v1/calendar/bs-to-ad?bs="+time.Date(body.BS.Year, time.Month(body.BS.Month), body.BS.Day, 0, 0, 0, 0, time.UTC).Format("2006-01-02"), nil)
	rr2 := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr2, req2)
	if rr2.Code != 200 {
		t.Fatalf("bs-to-ad code=%d %s", rr2.Code, rr2.Body.String())
	}
}

func TestBSAdjustments(t *testing.T) {
	srv := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/v1/calendar/bs-adjustments", nil)
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["scheme"] == nil || body["years"] == nil {
		t.Fatalf("body=%v", body)
	}
	if _, ok := body["nonzero_months"]; !ok {
		t.Fatalf("missing nonzero_months: %v", body)
	}
}

func TestBSYearMonth(t *testing.T) {
	srv := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/v1/calendar/bs/year?year=2083", nil)
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("year code=%d %s", rr.Code, rr.Body.String())
	}
	var year bs.YearView
	if err := json.Unmarshal(rr.Body.Bytes(), &year); err != nil {
		t.Fatal(err)
	}
	if year.Year != 2083 || len(year.Months) != 12 || year.Source != "civil" {
		t.Fatalf("year=%+v", year)
	}
	req2 := httptest.NewRequest(http.MethodGet, "/v1/calendar/bs/month?year=2083&month=4", nil)
	rr2 := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr2, req2)
	if rr2.Code != 200 {
		t.Fatalf("month code=%d %s", rr2.Code, rr2.Body.String())
	}
	var month bs.MonthView
	if err := json.Unmarshal(rr2.Body.Bytes(), &month); err != nil {
		t.Fatal(err)
	}
	if month.DaysInMonth != len(month.Days) || month.NameEN != "Shrawan" {
		t.Fatalf("month=%+v", month)
	}
	found := false
	for _, d := range month.Days {
		if d.AD == "2026-08-08" && d.BS.Day == 23 {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected BS 2083-04-23 = 2026-08-08")
	}
}

func TestKundali(t *testing.T) {
	srv := testServer(t)
	body := `{"lat":28.6,"lon":77.2,"tz":"Asia/Kolkata","birth_time":"1990-05-15T10:30:00Z","include_vargas":true,"include_dasha":true}`
	req := httptest.NewRequest(http.MethodPost, "/v1/kundali", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
}

func TestPlacesSearch(t *testing.T) {
	srv := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/v1/places/search?q=Delhi", nil)
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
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
	req := httptest.NewRequest(http.MethodGet, "/v1/places/search", nil)
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), `"query required"`) {
		t.Fatalf("body=%s", rr.Body.String())
	}
}

func TestBSOutOfRangeSanitized(t *testing.T) {
	srv := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/v1/calendar/bs/year?year=1", nil)
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	body := rr.Body.String()
	if !strings.Contains(body, "bs date out of supported range") {
		t.Fatalf("expected sanitized message, got %s", body)
	}
	if strings.Contains(body, "no data") || strings.Contains(body, "year 1") {
		t.Fatalf("leaked internal detail: %s", body)
	}
}

func TestPlacesTimezone(t *testing.T) {
	srv := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/v1/places/timezone?lat=28.61&lon=77.21", nil)
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
}

func TestShadbala(t *testing.T) {
	srv := testServer(t)
	body := `{"lat":28.6,"lon":77.2,"tz":"Asia/Kolkata","birth_time":"1990-05-15T10:30:00Z"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/shadbala", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
}

func TestAshtakavarga(t *testing.T) {
	srv := testServer(t)
	body := `{"lat":28.6,"lon":77.2,"tz":"Asia/Kolkata","birth_time":"1990-05-15T10:30:00Z"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/ashtakavarga", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
}

func TestMatch(t *testing.T) {
	srv := testServer(t)
	body := `{"boy":{"lat":28.6,"lon":77.2,"tz":"Asia/Kolkata","birth_time":"1990-05-15T10:30:00Z"},"girl":{"lat":19.07,"lon":72.87,"tz":"Asia/Kolkata","birth_time":"1992-08-20T14:00:00Z"}}`
	req := httptest.NewRequest(http.MethodPost, "/v1/match", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
}

func TestEventsRangeCap(t *testing.T) {
	srv := testServer(t)
	srv.Opts.MaxRangeDays = 30
	req := httptest.NewRequest(http.MethodGet, "/v1/events?from=2020-01-01&to=2021-01-01", nil)
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
}

func TestAuthRequiredOnV1(t *testing.T) {
	srv := testServer(t)
	h := auth.Middleware(denyAll{})(srv.Mux)

	req := httptest.NewRequest(http.MethodGet, "/v1/license", nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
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

func TestMatchClientValidationError(t *testing.T) {
	srv := testServer(t)
	body := `{"boy":{"lat":28.6,"lon":77.2,"tz":"Asia/Kolkata","birth_time":"not-rfc3339"},"girl":{"lat":19.07,"lon":72.87,"tz":"Asia/Kolkata","birth_time":"1992-08-20T14:00:00Z"}}`
	req := httptest.NewRequest(http.MethodPost, "/v1/match", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), "boy:") || !strings.Contains(rr.Body.String(), "birth_time") {
		t.Fatalf("body=%s", rr.Body.String())
	}
}

func TestRashifalDailyAPI(t *testing.T) {
	srv := testServer(t)
	req := httptest.NewRequest(http.MethodGet,
		"/v1/rashifal/daily?lat=27.71&lon=85.32&tz=Asia/Kathmandu&date=2026-09-06", nil)
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	var body struct {
		Period     string `json:"period"`
		Scheme     string `json:"scheme"`
		Date       string `json:"date"`
		ScoreGuide struct {
			RulesEN []string `json:"rules_en"`
		} `json:"score_guide"`
		Signs []struct {
			Rashi          int    `json:"rashi"`
			ScoreExplainEN string `json:"score_explain_en"`
		} `json:"signs"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Period != "day" || body.Scheme != "moon_sign_gochara_v2" || body.Date != "2026-09-06" {
		t.Fatalf("%+v", body)
	}
	if len(body.Signs) != 12 {
		t.Fatalf("signs=%d", len(body.Signs))
	}
	if len(body.ScoreGuide.RulesEN) == 0 {
		t.Fatal("missing score_guide")
	}
	if body.Signs[0].ScoreExplainEN == "" {
		t.Fatalf("sign explain missing: %+v", body.Signs[0])
	}
}

func TestRashifalWeeklyMonthlyYearlyAPI(t *testing.T) {
	srv := testServer(t)
	week := httptest.NewRequest(http.MethodGet,
		"/v1/rashifal/weekly?lat=27.71&lon=85.32&tz=Asia/Kathmandu&date=2026-09-09&rashi=5", nil)
	wrr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(wrr, week)
	if wrr.Code != 200 {
		t.Fatalf("weekly code=%d body=%s", wrr.Code, wrr.Body.String())
	}
	var wbody struct {
		Period      string `json:"period"`
		SampleCount int    `json:"sample_count"`
		Signs       []struct {
			Rashi int `json:"rashi"`
		} `json:"signs"`
	}
	if err := json.Unmarshal(wrr.Body.Bytes(), &wbody); err != nil {
		t.Fatal(err)
	}
	if wbody.Period != "week" || wbody.SampleCount != 7 || len(wbody.Signs) != 1 || wbody.Signs[0].Rashi != 5 {
		t.Fatalf("%+v", wbody)
	}

	month := httptest.NewRequest(http.MethodGet,
		"/v1/rashifal/monthly?lat=28.61&lon=77.21&tz=Asia/Kolkata&year=2026&month=9", nil)
	mrr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(mrr, month)
	if mrr.Code != 200 {
		t.Fatalf("monthly code=%d body=%s", mrr.Code, mrr.Body.String())
	}

	year := httptest.NewRequest(http.MethodGet,
		"/v1/rashifal/yearly?lat=28.61&lon=77.21&tz=Asia/Kolkata&year=2026", nil)
	yrr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(yrr, year)
	if yrr.Code != 200 {
		t.Fatalf("yearly code=%d body=%s", yrr.Code, yrr.Body.String())
	}
	var ybody struct {
		Period      string `json:"period"`
		SampleCount int    `json:"sample_count"`
		Signs       []any  `json:"signs"`
	}
	if err := json.Unmarshal(yrr.Body.Bytes(), &ybody); err != nil {
		t.Fatal(err)
	}
	if ybody.Period != "year" || ybody.SampleCount != 12 || len(ybody.Signs) != 12 {
		t.Fatalf("%+v", ybody)
	}
}

func TestSeasonsAPI(t *testing.T) {
	fe := fake.New()
	fe.AyanamsaDeg = 24.2
	fe.SunSpeed = 0.9856
	jan1 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	fe.BaseJD = ephemeris.TimeToJulianDay(jan1)
	fe.SunLon0 = ephemeris.Norm360(280.0 - fe.AyanamsaDeg)
	srv := testServerWithEph(t, fe)

	req := httptest.NewRequest(http.MethodGet, "/v1/seasons?year=2026&tz=Asia/Kathmandu", nil)
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	var body struct {
		Year   int    `json:"year"`
		Scheme string `json:"scheme"`
		Events []struct {
			Kind   string `json:"kind"`
			NameEN string `json:"name_en"`
		} `json:"events"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Year != 2026 || body.Scheme != "tropical_sun_cardinals_v1" || len(body.Events) != 4 {
		t.Fatalf("%+v", body)
	}
	kinds := map[string]bool{}
	for _, e := range body.Events {
		kinds[e.Kind] = true
		if e.NameEN == "" {
			t.Fatalf("empty name: %+v", e)
		}
	}
	for _, k := range []string{"vernal_equinox", "summer_solstice", "autumnal_equinox", "winter_solstice"} {
		if !kinds[k] {
			t.Fatalf("missing %s in %+v", k, kinds)
		}
	}
}

type denyAll struct{}

func (denyAll) ValidateM2M(ctx context.Context, raw string) (auth.Claims, error) {
	return auth.Claims{}, auth.ErrInvalidToken
}
