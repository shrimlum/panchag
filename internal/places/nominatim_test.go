package places_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/places"
)

func TestNominatimSearch(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("missing User-Agent")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[
		  {"display_name":"Kathmandu, Nepal","lat":"27.7172","lon":"85.3240","type":"city",
		   "address":{"city":"Kathmandu","country":"Nepal","state":"Bagmati"}}
		]`))
	}))
	t.Cleanup(ts.Close)

	n := places.NewNominatim("Panchang-Test/1.0", 5*time.Second)
	n.BaseURL = ts.URL
	n.HTTP = ts.Client()

	out, err := n.Search(context.Background(), "Kathmandu", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 || out[0].City != "Kathmandu" || out[0].Latitude < 27 {
		t.Fatalf("%+v", out)
	}
}

func TestTZFLookup(t *testing.T) {
	tz, err := places.NewTZF()
	if err != nil {
		t.Fatal(err)
	}
	name, err := tz.Lookup(28.61, 77.21)
	if err != nil {
		t.Fatal(err)
	}
	if name != "Asia/Kolkata" {
		t.Fatalf("got %q", name)
	}
}
