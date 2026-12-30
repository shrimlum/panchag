package api_test

import (
	"net/http"
	"testing"
)

func TestListEclipsesRejectsInvalidTimezone(t *testing.T) {
	srv := testServer(t)
	rr := connectJSON(t, srv.Handler, "/panchang.v1.EventsService/ListEclipses", map[string]any{
		"from": "2026-01-01",
		"to":   "2026-12-31",
		"lat":  28.61,
		"lon":  77.21,
		"tz":   "Not/AZone",
	})
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
}

func TestListSeasonsRejectsInvalidTimezone(t *testing.T) {
	srv := testServer(t)
	rr := connectJSON(t, srv.Handler, "/panchang.v1.EventsService/ListSeasons", map[string]any{
		"year": 2026,
		"tz":   "Not/AZone",
	})
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
}
