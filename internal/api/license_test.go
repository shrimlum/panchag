package api_test

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestGetLicensePointsAtAPISourceRepo(t *testing.T) {
	srv := testServer(t)
	rr := connectJSON(t, srv.Handler, "/panchang.v1.MetaService/GetLicense", map[string]any{})
	if rr.Code != 200 {
		t.Fatalf("status=%d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		Notice string `json:"notice"`
		Source string `json:"source"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Source != "https://github.com/shrimlum/panchag" && !strings.HasPrefix(got.Source, "https://github.com/shrimlum/panchag/tree/") {
		t.Fatalf("source=%q", got.Source)
	}
	if got.Notice == "" || !strings.Contains(strings.ToLower(got.Notice), "public repository") {
		t.Fatalf("notice=%q", got.Notice)
	}
}
