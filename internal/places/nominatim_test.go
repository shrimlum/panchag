package places_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/places"
)

func TestNominatimSearchCachesIdenticalQueries(t *testing.T) {
	var hits int32
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[
		  {"display_name":"Kathmandu, Nepal","lat":"27.7172","lon":"85.3240","type":"city",
		   "address":{"city":"Kathmandu","country":"Nepal","state":"Bagmati"}}
		]`))
	}))
	t.Cleanup(ts.Close)

	n := places.NewNominatim("Panchang-Test/1.0", 5*time.Second)
	n.BaseURL = ts.URL
	n.HTTP.Transport = ts.Client().Transport

	out1, err := n.Search(context.Background(), "  Kathmandu ", 5)
	if err != nil {
		t.Fatal(err)
	}
	out2, err := n.Search(context.Background(), "kathmandu", 5)
	if err != nil {
		t.Fatal(err)
	}
	if atomic.LoadInt32(&hits) != 1 {
		t.Fatalf("upstream hits=%d want 1", hits)
	}
	if len(out1) != 1 || len(out2) != 1 || out1[0].City != out2[0].City {
		t.Fatalf("out1=%+v out2=%+v", out1, out2)
	}
}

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
	// Keep CheckRedirect bound to n; only swap transport to the test server.
	n.HTTP.Transport = ts.Client().Transport

	out, err := n.Search(context.Background(), "Kathmandu", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 || out[0].City != "Kathmandu" || out[0].Latitude < 27 {
		t.Fatalf("%+v", out)
	}
}

func TestNominatimRejectsCrossHostRedirect(t *testing.T) {
	evil := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{"display_name":"evil","lat":"1","lon":"2"}]`))
	}))
	t.Cleanup(evil.Close)

	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, evil.URL+"/?q=x", http.StatusFound)
	}))
	t.Cleanup(good.Close)

	n := places.NewNominatim("Panchang-Test/1.0", 5*time.Second)
	n.BaseURL = good.URL
	n.HTTP.Transport = good.Client().Transport

	_, err := n.Search(context.Background(), "x", 1)
	if err == nil {
		t.Fatal("expected redirect rejection")
	}
	if !strings.Contains(err.Error(), "disallowed host") {
		t.Fatalf("err=%v", err)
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

// The default must identify this project, not whoever happens to run it.
func TestDefaultUserAgentIsProjectNeutral(t *testing.T) {
	const want = "panchang-api (+https://github.com/shrimlum/panchag)"
	if got := places.NewNominatim("", 0).UserAgent; got != want {
		t.Fatalf("user agent %q want %q", got, want)
	}
}
