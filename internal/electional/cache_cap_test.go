package electional

import (
	"context"
	"testing"

	"github.com/shrimlum/panchang/internal/domain"
	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/panchang"
)

func TestCapCacheBoundsSize(t *testing.T) {
	m := map[int]int{}
	for i := range electionalCacheCap * 3 {
		capCache(m)
		m[i] = i
		if len(m) > electionalCacheCap {
			t.Fatalf("len=%d exceeds cap %d", len(m), electionalCacheCap)
		}
	}
	if _, ok := m[electionalCacheCap*3-1]; !ok {
		t.Fatal("newest entry was evicted")
	}
}

type ekadashiStub struct{ PanchangProvider }

func (ekadashiStub) Udaya(_ context.Context, req panchang.DailyRequest) (*panchang.UdayaResult, error) {
	res := &panchang.UdayaResult{Sunrise: req.Date}
	switch req.Date.Format("01-02") {
	case "07-25":
		res.LunarMonth.Number = ashadhaLunarMonth
	case "11-20":
		res.LunarMonth.Number = kartikLunarMonth
	default:
		return res, nil
	}
	res.Tithi.Number, res.Tithi.Paksha = shuklaEkadashi, "Shukla"
	return res, nil
}

func TestChaturmasCacheStaysCapped(t *testing.T) {
	s := &Service{Panchang: ekadashiStub{}, chaturmas: map[chaturmasCacheKey]ChaturmasBounds{}}
	for y := range electionalCacheCap {
		s.chaturmas[chaturmasCacheKey{year: -y}] = ChaturmasBounds{}
	}
	req := ForRequest{Location: domain.Location{Timezone: "UTC"}, Ayanamsa: ephemeris.AyanamsaLahiri}
	if _, err := s.chaturmasBounds(context.Background(), req, 2026); err != nil {
		t.Fatal(err)
	}
	if n := len(s.chaturmas); n > electionalCacheCap {
		t.Fatalf("cache len=%d exceeds cap %d", n, electionalCacheCap)
	}
}
