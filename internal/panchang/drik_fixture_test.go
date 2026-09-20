package panchang_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type drikFixture struct {
	ID       string `json:"id"`
	Source   string `json:"source"`
	Location struct {
		Name string  `json:"name"`
		Lat  float64 `json:"lat"`
		Lon  float64 `json:"lon"`
		Tz   string  `json:"tz"`
		Alt  float64 `json:"alt"`
	} `json:"location"`
	Date     string `json:"date"`
	Ayanamsa string `json:"ayanamsa"`
	Expect   struct {
		SunriseLocal        string   `json:"sunrise_local"`
		SunsetLocal         string   `json:"sunset_local"`
		MoonriseLocal       string   `json:"moonrise_local"`
		MoonsetLocal        string   `json:"moonset_local"`
		NishitaStartLocal   string   `json:"nishita_start_local"`
		NishitaEndLocal     string   `json:"nishita_end_local"`
		BrahmaStartLocal    string   `json:"brahma_start_local"`
		BrahmaEndLocal      string   `json:"brahma_end_local"`
		AbhijitStartLocal   string   `json:"abhijit_start_local"`
		AbhijitEndLocal     string   `json:"abhijit_end_local"`
		VijayaStartLocal    string   `json:"vijaya_start_local"`
		VijayaEndLocal      string   `json:"vijaya_end_local"`
		DurMuhurtamStart    string   `json:"dur_muhurtam_start_local"`
		DurMuhurtamEnd      string   `json:"dur_muhurtam_end_local"`
		RahuStartLocal      string   `json:"rahu_start_local"`
		RahuEndLocal        string   `json:"rahu_end_local"`
		YamagandaStart      string   `json:"yamaganda_start_local"`
		YamagandaEnd        string   `json:"yamaganda_end_local"`
		GulikaStartLocal    string   `json:"gulika_start_local"`
		GulikaEndLocal      string   `json:"gulika_end_local"`
		GodhuliStartLocal   string   `json:"godhuli_start_local"`
		GodhuliEndLocal     string   `json:"godhuli_end_local"`
		PratahStartLocal    string   `json:"pratah_sandhya_start_local"`
		PratahEndLocal      string   `json:"pratah_sandhya_end_local"`
		SayahnaStartLocal   string   `json:"sayahna_sandhya_start_local"`
		SayahnaEndLocal     string   `json:"sayahna_sandhya_end_local"`
		SarvarthaStart      string   `json:"sarvartha_siddhi_start_local"`
		SarvarthaEnd        string   `json:"sarvartha_siddhi_end_local"`
		AmritKalamStart     string   `json:"amrit_kalam_start_local"`
		AmritKalamEnd       string   `json:"amrit_kalam_end_local"`
		ChogAmritStart      string   `json:"choghadiya_first_amrit_start_local"`
		ChogAmritEnd        string   `json:"choghadiya_first_amrit_end_local"`
		Hora0Lord           string   `json:"hora0_lord"`
		Hora0StartLocal     string   `json:"hora0_start_local"`
		Hora0EndLocal       string   `json:"hora0_end_local"`
		PanchakaRahitaCount int      `json:"panchaka_rahita_count"`
		GandaMoolStartLocal string   `json:"ganda_mool_start_local"`
		GandaMoolEndLocal   string   `json:"ganda_mool_end_local"`
		UdayaLagnaMinCount  int      `json:"udaya_lagna_min_count"`
		Panchak             *bool    `json:"panchak"`
		GandaMool           *bool    `json:"ganda_mool"`
		Vinchudo            *bool    `json:"vinchudo"`
		TithiNumber         int      `json:"tithi_number"`
		TithiEndsLocal      string   `json:"tithi_ends_local"`
		NakshatraNumber     int      `json:"nakshatra_number"`
		NakshatraEndsLocal  string   `json:"nakshatra_ends_local"`
		YogaNumber          int      `json:"yoga_number"`
		YogaEndsLocal       string   `json:"yoga_ends_local"`
		KaranaName          string   `json:"karana_name"`
		VaraEnglish         string   `json:"vara_english"`
		LunarMonthNumber    int      `json:"lunar_month_number"`
		LunarMonthName      string   `json:"lunar_month_name"`
		PurnimantaNumber    int      `json:"purnimanta_number"`
		PurnimantaName      string   `json:"purnimanta_name"`
		Adhika              *bool    `json:"adhika"`
		SolarMonthNumber    int      `json:"solar_month_number"`
		SolarMonthDay       int      `json:"solar_month_day"`
		IsSankrantiDay      *bool    `json:"is_sankranti_day"`
		Festivals           []string `json:"festivals"`
	} `json:"expect"`
	Tolerances struct {
		SunriseSeconds  int `json:"sunrise_seconds"`
		SunsetSeconds   int `json:"sunset_seconds"`
		MoonriseSeconds int `json:"moonrise_seconds"`
		MoonsetSeconds  int `json:"moonset_seconds"`
		NishitaSeconds  int `json:"nishita_seconds"`
		MuhurtaSeconds  int `json:"muhurta_seconds"`
		YogaSeconds     int `json:"yoga_seconds"`
		AngaEndSeconds  int `json:"anga_end_seconds"`
		AngaNumberSlack int `json:"anga_number_slack"`
	} `json:"tolerances"`
}

func drikDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", "testdata", "drik"))
}

func loadDrikFixtures(t *testing.T) []drikFixture {
	t.Helper()
	dir := drikDir(t)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []drikFixture
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		var f drikFixture
		if err := json.Unmarshal(b, &f); err != nil {
			t.Fatalf("%s: %v", e.Name(), err)
		}
		if f.ID == "" || f.Date == "" || f.Location.Tz == "" {
			continue // yearly lists / festival pins sit beside day-page fixtures
		}
		if _, err := time.Parse("2006-01-02", f.Date); err != nil {
			t.Fatalf("%s: bad date: %v", e.Name(), err)
		}
		out = append(out, f)
	}
	if len(out) == 0 {
		t.Fatal("no drik fixtures found")
	}
	return out
}

func TestDrikFixturesLoad(t *testing.T) {
	fs := loadDrikFixtures(t)
	if len(fs) < 4 {
		t.Fatalf("expected ≥4 fixtures, got %d", len(fs))
	}
}
