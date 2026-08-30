package panchang_test

import (
	"context"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/computecache"
	"github.com/shrimlum/panchang/internal/computecache/fake"
	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	fakeeph "github.com/shrimlum/panchang/internal/ephemeris/fake"
	"github.com/shrimlum/panchang/internal/panchang"
)

func TestDailyBlobRoundTrip(t *testing.T) {
	base := &panchang.Service{Eph: fakeeph.New()}
	req := panchang.DailyRequest{
		Location: domain.Location{Latitude: 27.7172, Longitude: 85.324, Timezone: "Asia/Kathmandu"},
		Date:     time.Date(2026, 8, 15, 0, 0, 0, 0, time.UTC),
		Ayanamsa: ephemeris.AyanamsaLahiri,
	}
	orig, err := base.Daily(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	blob := panchang.PackDailyBlob(orig)
	meta := panchang.DailyMeta{Date: req.Date, Location: req.Location, Ayanamsa: req.Ayanamsa}
	got := panchang.HydrateDailyBlob(blob, meta)
	if got == nil {
		t.Fatal("nil hydrate")
	}
	if got.Date != orig.Date || got.Tithi.Number != orig.Tithi.Number {
		t.Fatalf("mismatch date=%s tithi=%d", got.Date, got.Tithi.Number)
	}
}

func TestCachedServiceSkipsSecondCompute(t *testing.T) {
	base := &panchang.Service{Eph: fakeeph.New()}
	cached := &panchang.CachedService{
		Service: base,
		Cache:   &computecache.CacheAside{Store: fake.New(), Codec: computecache.MsgpackCodec{}, TTL: time.Hour},
	}
	req := panchang.DailyRequest{
		Location: domain.Location{Latitude: 27.7172, Longitude: 85.324, Timezone: "Asia/Kathmandu"},
		Date:     time.Date(2026, 8, 15, 0, 0, 0, 0, time.UTC),
		Ayanamsa: ephemeris.AyanamsaLahiri,
	}
	if _, err := cached.Daily(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	base.Eph = nil
	if _, err := cached.Daily(context.Background(), req); err != nil {
		t.Fatalf("cache hit failed: %v", err)
	}
}
