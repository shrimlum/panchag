package api_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/ephemeris/fake"
)

func TestEclipsesGlobal(t *testing.T) {
	srv := testServer(t)
	rr := connectJSON(t, srv.Mux, "/panchang.v1.EventsService/ListEclipses", map[string]any{
		"from": "2026-01-01",
		"to":   "2026-12-31",
	})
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
	rr := connectJSON(t, srv.Mux, "/panchang.v1.EventsService/ListEclipses", map[string]any{
		"from": "2026-01-01",
		"to":   "2026-12-31",
		"lat":  28.61,
		"lon":  77.21,
		"tz":   "Asia/Kolkata",
	})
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

func TestEvents(t *testing.T) {
	srv := testServer(t)
	rr := connectJSON(t, srv.Mux, "/panchang.v1.EventsService/ListEvents", map[string]any{
		"from": "2026-08-01",
		"to":   "2026-08-20",
	})
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
}

func TestEventsRangeCap(t *testing.T) {
	srv := testServer(t)
	srv.Opts.MaxRangeDays = 30
	rr := connectJSON(t, srv.Mux, "/panchang.v1.EventsService/ListEvents", map[string]any{
		"from": "2020-01-01",
		"to":   "2021-01-01",
	})
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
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

	rr := connectJSON(t, srv.Mux, "/panchang.v1.EventsService/ListSeasons", map[string]any{
		"year": 2026,
		"tz":   "Asia/Kathmandu",
	})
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
