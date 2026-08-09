// Package places resolves place names to coordinates (and optional IANA timezone).
package places

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// ErrQueryRequired is returned when Search is called with an empty query.
var ErrQueryRequired = errors.New("query required")


// Place is a geocoded location suitable for panchang API inputs.
type Place struct {
	DisplayName string  `json:"display_name"`
	Latitude    float64 `json:"lat"`
	Longitude   float64 `json:"lon"`
	Timezone    string  `json:"timezone,omitempty"`
	Country     string  `json:"country,omitempty"`
	State       string  `json:"state,omitempty"`
	City        string  `json:"city,omitempty"`
	Type        string  `json:"type,omitempty"`
}

// Geocoder looks up places by free-text query.
type Geocoder interface {
	Search(ctx context.Context, query string, limit int) ([]Place, error)
}

// TimezoneLookup maps coordinates to an IANA timezone name.
type TimezoneLookup interface {
	Lookup(lat, lon float64) (string, error)
}

// Service combines geocoding with timezone enrichment.
type Service struct {
	Geocoder Geocoder
	Timezone TimezoneLookup // optional
}

// SearchRequest is a place search query.
type SearchRequest struct {
	Query string
	Limit int
}

// Search returns geocoded candidates; timezone is filled when Timezone is set.
func (s *Service) Search(ctx context.Context, req SearchRequest) ([]Place, error) {
	if s == nil || s.Geocoder == nil {
		return nil, fmt.Errorf("places: geocoder not configured")
	}
	q := strings.TrimSpace(req.Query)
	if q == "" {
		return nil, ErrQueryRequired
	}
	limit := req.Limit
	if limit <= 0 {
		limit = 5
	}
	if limit > 20 {
		limit = 20
	}
	out, err := s.Geocoder.Search(ctx, q, limit)
	if err != nil {
		return nil, err
	}
	if s.Timezone == nil {
		return out, nil
	}
	for i := range out {
		tz, err := s.Timezone.Lookup(out[i].Latitude, out[i].Longitude)
		if err == nil && tz != "" {
			out[i].Timezone = tz
		}
	}
	return out, nil
}
