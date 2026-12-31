package api_test

import (
	"encoding/json"
	"testing"
)

func TestMuhurtaDaily(t *testing.T) {
	srv := testServer(t)
	rr := connectJSON(t, srv.Mux, "/panchang.v1.MuhurtaService/GetDaily", map[string]any{
		"location": loc(28.61, 77.21, "Asia/Kolkata", "2026-08-05"),
	})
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
	rr := connectJSON(t, srv.Mux, "/panchang.v1.MuhurtaService/ForPurpose", map[string]any{
		"location": loc(27.71, 85.32, "Asia/Kathmandu", "2026-08-15"),
		"purpose":  "buy_vehicle",
	})
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	var body struct {
		Purpose     string   `json:"purpose"`
		Eligible    bool     `json:"eligible"`
		GateReasons []string `json:"gate_reasons"`
		Windows     []struct {
			Score float64 `json:"score"`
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
	rr := connectJSON(t, srv.Mux, "/panchang.v1.MuhurtaService/ForPurpose", map[string]any{
		"location": loc(28.61, 77.21, "Asia/Kolkata", "2026-08-05"),
		"purpose":  "medical",
	})
	if rr.Code != 400 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
}

func TestMuhurtaForStartPoojaRitual(t *testing.T) {
	srv := testServer(t)
	rr := connectJSON(t, srv.Mux, "/panchang.v1.MuhurtaService/ForPurpose", map[string]any{
		"location": loc(28.61, 77.21, "Asia/Kolkata", "2026-08-05"),
		"purpose":  "start_pooja",
	})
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
	rr := connectJSON(t, srv.Mux, "/panchang.v1.MuhurtaService/ForPurpose", map[string]any{
		"location": loc(27.71, 85.32, "Asia/Kathmandu", "2026-08-11"),
		"purpose":  "namkaran",
	})
	if rr.Code != 400 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
}

func TestMuhurtaDailyHighlights(t *testing.T) {
	srv := testServer(t)
	rr := connectJSON(t, srv.Mux, "/panchang.v1.MuhurtaService/GetDaily", map[string]any{
		"location": loc(27.71, 85.32, "Asia/Kathmandu", "2026-08-15"),
	})
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	var body struct {
		Highlights struct {
			Auspicious []struct {
				Name string `json:"name"`
			} `json:"auspicious"`
			GoodWindows []struct {
				Choghadiya string  `json:"choghadiya"`
				Score      float64 `json:"score"`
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
