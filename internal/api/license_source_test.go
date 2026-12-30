package api_test

import (
	"encoding/json"
	"testing"
)

func TestGetLicenseSourceTracksBuildCommit(t *testing.T) {
	const repo = "https://github.com/shrimlum/panchag"
	for _, tc := range []struct{ commit, want string }{
		{"", repo},
		{"  ", repo},
		{"1930f1d", repo + "/tree/1930f1d"},
	} {
		t.Setenv("SOURCE_COMMIT", tc.commit)
		rr := connectJSON(t, testServer(t).Handler, "/panchang.v1.MetaService/GetLicense", map[string]any{})
		var got struct {
			Source string `json:"source"`
		}
		if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
			t.Fatal(err)
		}
		if got.Source != tc.want {
			t.Errorf("SOURCE_COMMIT=%q source=%q want %q", tc.commit, got.Source, tc.want)
		}
	}
}
