package api_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/bs"
)

func TestSankrantiAPI(t *testing.T) {
	srv := testServer(t)
	rr := connectJSON(t, srv.Mux, "/panchang.v1.EventsService/NextSankranti", map[string]any{
		"from": "2026-08-01",
	})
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
	rr := connectJSON(t, srv.Mux, "/panchang.v1.CalendarService/AdToBs", map[string]any{
		"date": "2024-01-27",
	})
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
	// Round-trip via BsToAd
	bsStr := time.Date(body.BS.Year, time.Month(body.BS.Month), body.BS.Day, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
	rr2 := connectJSON(t, srv.Mux, "/panchang.v1.CalendarService/BsToAd", map[string]any{
		"bs": bsStr,
	})
	if rr2.Code != 200 {
		t.Fatalf("bs-to-ad code=%d %s", rr2.Code, rr2.Body.String())
	}
}

func TestBSAdjustments(t *testing.T) {
	srv := testServer(t)
	rr := connectJSON(t, srv.Mux, "/panchang.v1.CalendarService/BsAdjustments", map[string]any{})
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
	rr := connectJSON(t, srv.Mux, "/panchang.v1.CalendarService/BsYear", map[string]any{
		"year": 2083,
	})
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
	rr2 := connectJSON(t, srv.Mux, "/panchang.v1.CalendarService/BsMonth", map[string]any{
		"year":  2083,
		"month": 4,
	})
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

func TestBSOutOfRangeSanitized(t *testing.T) {
	srv := testServer(t)
	rr := connectJSON(t, srv.Mux, "/panchang.v1.CalendarService/BsYear", map[string]any{
		"year": 1,
	})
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
