package api_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestKundali(t *testing.T) {
	srv := testServer(t)
	rr := connectJSON(t, srv.Mux, "/panchang.v1.ChartService/CastKundali", map[string]any{
		"lat":            28.6,
		"lon":            77.2,
		"tz":             "Asia/Kolkata",
		"birth_time":     "1990-05-15T10:30:00Z",
		"include_vargas": true,
		"include_dasha":  true,
	})
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
}

func TestShadbala(t *testing.T) {
	srv := testServer(t)
	rr := connectJSON(t, srv.Mux, "/panchang.v1.ChartService/Shadbala", map[string]any{
		"lat":        28.6,
		"lon":        77.2,
		"tz":         "Asia/Kolkata",
		"birth_time": "1990-05-15T10:30:00Z",
	})
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	var body struct {
		Planets []struct {
			Planet     string `json:"planet"`
			Components struct {
				TotalRupa   float64 `json:"total_rupa"`
				SthanaParts struct {
					Total float64 `json:"total"`
				} `json:"sthana_parts"`
			} `json:"components"`
		} `json:"planets"`
		Bhavas []struct {
			House int `json:"house"`
		} `json:"bhavas"`
		Note string `json:"note"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Planets) != 7 {
		t.Fatalf("planets %d", len(body.Planets))
	}
	if len(body.Bhavas) != 12 {
		t.Fatalf("bhavas %d", len(body.Bhavas))
	}
	if body.Planets[0].Components.SthanaParts.Total <= 0 {
		t.Fatalf("missing sthana_parts: %+v", body.Planets[0])
	}
	if !strings.Contains(body.Note, "BPHS") {
		t.Fatalf("note=%q", body.Note)
	}
}

func TestAshtakavarga(t *testing.T) {
	srv := testServer(t)
	rr := connectJSON(t, srv.Mux, "/panchang.v1.ChartService/Ashtakavarga", map[string]any{
		"lat":        28.6,
		"lon":        77.2,
		"tz":         "Asia/Kolkata",
		"birth_time": "1990-05-15T10:30:00Z",
	})
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
}

func TestMatch(t *testing.T) {
	srv := testServer(t)
	rr := connectJSON(t, srv.Mux, "/panchang.v1.ChartService/Match", map[string]any{
		"boy": map[string]any{
			"lat": 28.6, "lon": 77.2, "tz": "Asia/Kolkata",
			"birth_time": "1990-05-15T10:30:00Z",
		},
		"girl": map[string]any{
			"lat": 19.07, "lon": 72.87, "tz": "Asia/Kolkata",
			"birth_time": "1992-08-20T14:00:00Z",
		},
	})
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
}

func TestMatchClientValidationError(t *testing.T) {
	srv := testServer(t)
	rr := connectJSON(t, srv.Mux, "/panchang.v1.ChartService/Match", map[string]any{
		"boy": map[string]any{
			"lat": 28.6, "lon": 77.2, "tz": "Asia/Kolkata",
			"birth_time": "not-rfc3339",
		},
		"girl": map[string]any{
			"lat": 19.07, "lon": 72.87, "tz": "Asia/Kolkata",
			"birth_time": "1992-08-20T14:00:00Z",
		},
	})
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	msg := connectErrMessage(t, rr)
	if !strings.Contains(msg, "boy:") || !strings.Contains(msg, "birth_time") {
		t.Fatalf("message=%s", msg)
	}
}
