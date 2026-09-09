package api_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/shrimlum/panchang/internal/api"
	"github.com/shrimlum/panchang/internal/festival"
	"github.com/shrimlum/panchang/internal/panchang"
)

type fakeFestival struct {
	day *festival.DayResult
}

func (f fakeFestival) Day(ctx context.Context, req festival.DayRequest) (*festival.DayResult, error) {
	return f.day, nil
}

func (f fakeFestival) Month(ctx context.Context, req festival.MonthRequest) (*festival.MonthResult, error) {
	return &festival.MonthResult{}, nil
}

type fakePanchang struct{}

func (fakePanchang) Daily(ctx context.Context, req panchang.DailyRequest) (*panchang.DailyResult, error) {
	return &panchang.DailyResult{}, nil
}

func TestFestivalHandlerWithFakeDeps(t *testing.T) {
	srv := api.NewServer(api.Deps{
		Panchang: fakePanchang{},
		Festival: fakeFestival{day: &festival.DayResult{
			Date: "2024-01-15", Timezone: "UTC",
			Festivals: []festival.Match{{ID: "test", Name: "Test Festival"}},
		}},
	})
	req := httptest.NewRequest(http.MethodGet,
		"/v1/festivals?lat=27.7&lon=85.3&tz=Asia/Kathmandu&date=2024-01-15", nil)
	rr := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), "Test Festival") {
		t.Fatalf("body=%s", rr.Body.String())
	}
}
