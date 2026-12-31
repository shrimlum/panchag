package planets

import (
	"context"
	"fmt"
	"time"

	"github.com/shrimlum/panchang/internal/ephemeris"
	"github.com/shrimlum/panchang/internal/sankranti"
)

func (s *Service) sankrantiEvents(ctx context.Context, req RangeRequest) ([]Event, error) {
	sk := s.Sankranti
	if sk == nil {
		sk = &sankranti.Service{Eph: s.Eph}
	}
	var out []Event
	t := req.From
	for t.Before(req.To) {
		ing, err := sk.NextIngress(ctx, t, req.Ayanamsa)
		if err != nil {
			return out, nil // no more within horizon
		}
		if ing.Time.After(req.To) {
			break
		}
		out = append(out, Event{
			Type:      EventSankranti,
			Body:      "Sun",
			Time:      ing.Time,
			Detail:    fmt.Sprintf("%s — Sun enters %s", ing.PrimaryName, ing.Rashi),
			Longitude: ing.Longitude,
			Name:      ing.PrimaryName,
			Names:     append([]string(nil), ing.CommonNames...),
			IntoSign:  ing.IntoSign,
		})
		t = ing.Time.Add(time.Minute)
	}
	return out, nil
}

// NextSankranti finds the next Sun sign ingress at or after from.
func (s *Service) NextSankranti(ctx context.Context, from time.Time, aya ephemeris.Ayanamsa) (*Event, error) {
	sk := s.Sankranti
	if sk == nil {
		sk = &sankranti.Service{Eph: s.Eph}
	}
	ing, err := sk.NextIngress(ctx, from, aya)
	if err != nil {
		return nil, err
	}
	return &Event{
		Type:      EventSankranti,
		Body:      "Sun",
		Time:      ing.Time,
		Detail:    fmt.Sprintf("Sankranti: Sun enters %s", ing.Rashi),
		Longitude: ing.Longitude,
	}, nil
}
