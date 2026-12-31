package api_test

import (
	"net/http"
	"testing"

	"github.com/shrimlum/panchang/internal/api"
)

func TestGetLicenseIsPublic(t *testing.T) {
	srv := testServerOpts(t, api.Options{Auth: denyAll{}, MaxRangeDays: 366})
	rr := connectJSON(t, srv.Handler, "/panchang.v1.MetaService/GetLicense", map[string]any{})
	if rr.Code != http.StatusOK {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
}
