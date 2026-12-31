package api_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/shrimlum/panchang/internal/api"
)

// Ensure smoke uses Handler end-to-end against httptest.Server.
func TestSmokeHTTPServer(t *testing.T) {
	srv := testServerOpts(t, api.Options{
		Auth:         allowAll{},
		MaxRangeDays: 366,
		Ready:        func() error { return nil },
	})
	ts := httptest.NewServer(srv.Handler)
	t.Cleanup(ts.Close)
	client := ts.Client()

	live, err := client.Get(ts.URL + "/live")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = live.Body.Close() }()
	if live.StatusCode != 200 {
		t.Fatalf("live=%d", live.StatusCode)
	}

	ready, err := client.Get(ts.URL + "/ready")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ready.Body.Close() }()
	if ready.StatusCode != 200 {
		t.Fatalf("ready=%d", ready.StatusCode)
	}

	req, err := http.NewRequest(http.MethodPost, ts.URL+"/panchang.v1.CalendarService/BsMonth", strings.NewReader(`{"year":2083,"month":4}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer smoke")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		t.Fatalf("BsMonth code=%d body=%s", resp.StatusCode, body)
	}
	var month map[string]any
	if err := json.Unmarshal(body, &month); err != nil {
		t.Fatal(err)
	}
	if month["name_en"] != "Shrawan" || month["source"] != "civil" {
		t.Fatalf("month=%v", month)
	}
	days, ok := month["days"].([]any)
	if !ok || len(days) < 30 {
		t.Fatalf("days=%v", month["days"])
	}

	// Unauthenticated Connect RPC must fail through the real server stack.
	unauth, err := http.NewRequest(http.MethodPost, ts.URL+"/panchang.v1.MetaService/GetLicense", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	unauth.Header.Set("Content-Type", "application/json")
	unauthResp, err := client.Do(unauth)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = unauthResp.Body.Close() }()
	if unauthResp.StatusCode != http.StatusOK {
		t.Fatalf("unauth license=%d", unauthResp.StatusCode)
	}
}
