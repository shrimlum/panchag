package api_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/api"
)

// Stalled anonymous license requests must not take compute slots from real callers.
func TestGetLicenseDoesNotUseInflightSlots(t *testing.T) {
	srv := testServerOpts(t, api.Options{MaxInflight: 1, MaxRangeDays: 366, Auth: allowAll{}})
	body, unblock := io.Pipe()
	req := httptest.NewRequest(http.MethodPost, "/panchang.v1.MetaService/GetLicense", body)
	req.Header.Set("Content-Type", "application/json")
	done := make(chan struct{})
	go func() {
		defer close(done)
		srv.Handler.ServeHTTP(httptest.NewRecorder(), req)
	}()
	time.Sleep(50 * time.Millisecond)

	rr := connectJSONAuth(t, srv.Handler, "/panchang.v1.MuhurtaService/ListPurposes", map[string]any{}, "Bearer tok")
	if rr.Code != http.StatusOK {
		t.Errorf("code=%d body=%s; stalled license request held the only slot", rr.Code, rr.Body.String())
	}
	_ = unblock.Close()
	<-done
}
