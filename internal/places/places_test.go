package places_test

import (
	"context"
	"errors"
	"testing"

	"github.com/shrimlum/panchang/internal/places"
)

type fakeGeo struct {
	hits []places.Place
	err  error
}

func (f fakeGeo) Search(ctx context.Context, query string, limit int) ([]places.Place, error) {
	_ = ctx
	_ = query
	_ = limit
	return f.hits, f.err
}

func TestServiceEnrichesTimezone(t *testing.T) {
	svc := &places.Service{
		Geocoder: fakeGeo{hits: []places.Place{
			{DisplayName: "Delhi, India", Latitude: 28.61, Longitude: 77.21},
		}},
		Timezone: places.StaticTimezone{Name: "Asia/Kolkata"},
	}
	out, err := svc.Search(context.Background(), places.SearchRequest{Query: "Delhi", Limit: 5})
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 || out[0].Timezone != "Asia/Kolkata" {
		t.Fatalf("%+v", out)
	}
}

func TestServiceRequiresQuery(t *testing.T) {
	svc := &places.Service{Geocoder: fakeGeo{}}
	_, err := svc.Search(context.Background(), places.SearchRequest{})
	if !errors.Is(err, places.ErrQueryRequired) {
		t.Fatalf("got %v want ErrQueryRequired", err)
	}
}
