package api_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/api"
	"github.com/shrimlum/panchang/internal/places"
)

func TestHandlerMaxInflight(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	geo := &blockingGeocoder{
		onEnter: func() {
			once.Do(func() { close(started) })
			<-release
		},
	}
	base := testServer(t)
	placeSvc := &places.Service{Geocoder: geo, Timezone: places.StaticTimezone{Name: "Asia/Kolkata"}}
	srv := api.NewServer(api.Deps{
		Panchang: base.Deps.Panchang, Festival: base.Deps.Festival,
		Muhurta: base.Deps.Muhurta, Electional: base.Deps.Electional, Planets: base.Deps.Planets,
		Sankranti: base.Deps.Sankranti, BS: base.Deps.BS,
		Eclipse: base.Deps.Eclipse, Kundali: base.Deps.Kundali,
		Shadbala: base.Deps.Shadbala, Rashifal: base.Deps.Rashifal, Season: base.Deps.Season,
		Places: placeSvc, Timezone: placeSvc.Timezone,
		Opts: api.Options{
			MaxInflight:  1,
			MaxRangeDays: 366,
			Logger:       slog.New(slog.NewTextHandler(io.Discard, nil)),
		},
	})

	done := make(chan int, 1)
	go func() {
		rr := connectJSON(t, srv.Handler, "/panchang.v1.PlacesService/Search", map[string]any{"q": "block"})
		done <- rr.Code
	}()

	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("first request did not enter geocoder")
	}

	rr2 := connectJSON(t, srv.Handler, "/panchang.v1.PlacesService/Search", map[string]any{"q": "other"})
	if rr2.Code != http.StatusServiceUnavailable {
		t.Fatalf("second code=%d body=%s want 503", rr2.Code, rr2.Body.String())
	}

	close(release)
	select {
	case code := <-done:
		if code != 200 {
			t.Fatalf("first finished code=%d", code)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("first request stuck")
	}
}

type blockingGeocoder struct {
	onEnter func()
}

func (b *blockingGeocoder) Search(ctx context.Context, query string, limit int) ([]places.Place, error) {
	if b.onEnter != nil {
		b.onEnter()
	}
	return []places.Place{{
		DisplayName: "Blocked", Latitude: 1, Longitude: 2, Timezone: "UTC",
	}}, nil
}
