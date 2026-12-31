package match

import (
	"context"
	"fmt"

	"github.com/shrimlum/panchang/internal/kundali"
)

// ChartCaster casts a janma kundali (injected for DIP / tests).
type ChartCaster interface {
	Cast(ctx context.Context, req kundali.Request) (*kundali.Chart, error)
}

// Service scores Ashta Koota from two birth requests via an injected chart caster.
type Service struct {
	Charts ChartCaster
}

// Compute casts boy and girl charts then scores compatibility.
func (s *Service) Compute(ctx context.Context, boy, girl kundali.Request) (*Result, error) {
	if s == nil || s.Charts == nil {
		return nil, fmt.Errorf("match: nil chart caster")
	}
	boyChart, err := s.Charts.Cast(ctx, boy)
	if err != nil {
		return nil, fmt.Errorf("boy: %w", err)
	}
	girlChart, err := s.Charts.Cast(ctx, girl)
	if err != nil {
		return nil, fmt.Errorf("girl: %w", err)
	}
	return FromCharts(boyChart, girlChart)
}
