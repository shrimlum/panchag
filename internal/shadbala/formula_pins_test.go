package shadbala_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"

	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/shadbala"
)

func formulaPinsPath(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "testdata", "shadbala", "formula_pins.json")
}

func TestFormulaPins(t *testing.T) {
	b, err := os.ReadFile(formulaPinsPath(t))
	if err != nil {
		t.Fatal(err)
	}
	var pins struct {
		Uccha []struct {
			Body   string  `json:"body"`
			Lon    float64 `json:"lon"`
			Virupa float64 `json:"virupa"`
		} `json:"uccha"`
		Kendradi       map[string]float64            `json:"kendradi"`
		Naisargika     map[string]float64            `json:"naisargika"`
		NatonnataDay   map[string]float64            `json:"natonnata_day"`
		NatonnataNight map[string]float64            `json:"natonnata_night"`
	}
	if err := json.Unmarshal(b, &pins); err != nil {
		t.Fatal(err)
	}
	bodyOf := map[string]ephemeris.Body{
		"Sun": ephemeris.Sun, "Moon": ephemeris.Moon, "Mars": ephemeris.Mars,
		"Mercury": ephemeris.Mercury, "Jupiter": ephemeris.Jupiter,
		"Venus": ephemeris.Venus, "Saturn": ephemeris.Saturn,
	}
	for _, u := range pins.Uccha {
		got := shadbala.UcchaVirupa(bodyOf[u.Body], u.Lon)
		if got < u.Virupa-0.5 || got > u.Virupa+0.5 {
			t.Fatalf("uccha %s@%.0f got %v want ~%v", u.Body, u.Lon, got, u.Virupa)
		}
	}
	for h, want := range pins.Kendradi {
		house, err := strconv.Atoi(h)
		if err != nil {
			t.Fatal(err)
		}
		if got := shadbala.KendradiVirupa(house); got != want {
			t.Fatalf("kendradi house %s got %v want %v", h, got, want)
		}
	}
	for name, want := range pins.Naisargika {
		if got := shadbala.NaisargikaVirupa(bodyOf[name]); got != want {
			t.Fatalf("naisargika %s got %v want %v", name, got, want)
		}
	}
	for name, want := range pins.NatonnataDay {
		if got := shadbala.NatonnataVirupa(bodyOf[name], true); got != want {
			t.Fatalf("natonnata day %s got %v want %v", name, got, want)
		}
	}
	for name, want := range pins.NatonnataNight {
		if got := shadbala.NatonnataVirupa(bodyOf[name], false); got != want {
			t.Fatalf("natonnata night %s got %v want %v", name, got, want)
		}
	}
}
