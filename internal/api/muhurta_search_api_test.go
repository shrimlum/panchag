package api_test

import (
	"encoding/json"
	"testing"
)

func TestMuhurtaPurposes(t *testing.T) {
	srv := testServer(t)
	rr := connectJSON(t, srv.Mux, "/panchang.v1.MuhurtaService/ListPurposes", map[string]any{})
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
	rr := connectJSON(t, srv.Mux, "/panchang.v1.MuhurtaService/ForPurpose", map[string]any{
		"location": loc(27.71, 85.32, "Asia/Kathmandu", "2026-08-15"),
		"purpose":  "buy_vehicle",
		"limit":    5,
	})
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	var body struct {
		BestTimes []struct {
			Score float64 `json:"score"`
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
	rr := connectJSON(t, srv.Mux, "/panchang.v1.MuhurtaService/Month", map[string]any{
		"location": loc(28.61, 77.21, "Asia/Kolkata", ""),
		"year":     2026,
		"month":    2,
		"purpose":  "marriage",
		"limit":    3,
	})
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
	rr := connectJSON(t, srv.Mux, "/panchang.v1.MuhurtaService/Month", map[string]any{
		"location": loc(28.61, 77.21, "Asia/Kolkata", ""),
		"year":     2026,
		"month":    2,
		"purpose":  "travel",
	})
	if rr.Code != 400 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
}
