package api_test

import (
	"encoding/json"
	"testing"
)

func TestRashifalDailyAPI(t *testing.T) {
	srv := testServer(t)
	rr := connectJSON(t, srv.Mux, "/panchang.v1.RashifalService/Daily", map[string]any{
		"location": loc(27.71, 85.32, "Asia/Kathmandu", "2026-09-06"),
	})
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
			Topics         []struct {
				ID     string `json:"id"`
				Status string `json:"status"`
			} `json:"topics"`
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
	if len(body.Signs[0].Topics) != 5 {
		t.Fatalf("topics=%d want 5: %+v", len(body.Signs[0].Topics), body.Signs[0].Topics)
	}
	if body.Signs[0].Topics[0].ID != "health" {
		t.Fatalf("first topic=%+v", body.Signs[0].Topics[0])
	}
}

func TestRashifalWeeklyMonthlyYearlyAPI(t *testing.T) {
	srv := testServer(t)
	wrr := connectJSON(t, srv.Mux, "/panchang.v1.RashifalService/Weekly", map[string]any{
		"location": loc(27.71, 85.32, "Asia/Kathmandu", "2026-09-09"),
		"rashi":    5,
	})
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

	mrr := connectJSON(t, srv.Mux, "/panchang.v1.RashifalService/Monthly", map[string]any{
		"location": loc(28.61, 77.21, "Asia/Kolkata", ""),
		"year":     2026,
		"month":    9,
	})
	if mrr.Code != 200 {
		t.Fatalf("monthly code=%d body=%s", mrr.Code, mrr.Body.String())
	}

	yrr := connectJSON(t, srv.Mux, "/panchang.v1.RashifalService/Yearly", map[string]any{
		"location": loc(28.61, 77.21, "Asia/Kolkata", ""),
		"year":     2026,
	})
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
