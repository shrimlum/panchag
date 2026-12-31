package ashtakavarga

import (
	"context"
	"fmt"

	"github.com/shrimlum/panchang/internal/kundali"
)

// ChartCaster casts a janma kundali (injected for DIP / tests).
type ChartCaster interface {
	Cast(ctx context.Context, req kundali.Request) (*kundali.Chart, error)
}

// Service computes ashtakavarga from a birth request via an injected chart caster.
type Service struct {
	Charts ChartCaster
}

// Compute casts the chart then builds BAV/SAV.
func (s *Service) Compute(ctx context.Context, req kundali.Request) (*Result, error) {
	if s == nil || s.Charts == nil {
		return nil, fmt.Errorf("ashtakavarga: nil chart caster")
	}
	chart, err := s.Charts.Cast(ctx, req)
	if err != nil {
		return nil, err
	}
	return ComputeFromChart(chart)
}
