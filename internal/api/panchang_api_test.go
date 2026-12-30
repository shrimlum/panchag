package api_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/shrimlum/panchang/internal/ephemeris/fake"
)

func TestDailyPanchang(t *testing.T) {
	srv := testServer(t)
	rr := connectJSON(t, srv.Mux, "/panchang.v1.PanchangService/GetDaily", map[string]any{
		"location": loc(28.61, 77.21, "Asia/Kolkata", "2026-08-05"),
	})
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
	rr := connectJSON(t, srv.Mux, "/panchang.v1.PanchangService/GetFestivalsDay", map[string]any{
		"location": loc(28.61, 77.21, "Asia/Kolkata", "2026-08-05"),
	})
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
	rr := connectJSON(t, srv.Mux, "/panchang.v1.PanchangService/GetFestivalsMonth", map[string]any{
		"location": loc(28.61, 77.21, "Asia/Kolkata", ""),
		"year":     2026,
		"month":    8,
	})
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

func TestFestivalsDayAnnual(t *testing.T) {
	// Frozen longitudes: classical amanta falls back to sun-sign proxy.
	// Sun in Cancer (sign 4) → Shravana (5); elong 270° → Krishna Ashtami.
	fe := fake.New()
	fe.SunLon0 = 100
	fe.MoonLon0 = 10 // Norm360(10-100)=270 → tithi 23
	fe.SunSpeed = 0
	fe.MoonSpeed = 0
	srv := testServerWithEph(t, fe)
	rr := connectJSON(t, srv.Mux, "/panchang.v1.PanchangService/GetFestivalsDay", map[string]any{
		"location": loc(28.61, 77.21, "Asia/Kolkata", "2026-09-04"),
	})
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
