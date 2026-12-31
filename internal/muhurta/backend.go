package muhurta

import "context"

// DailyComputer computes daily muhurta tables.
type DailyComputer interface {
	Daily(ctx context.Context, req DailyRequest) (*DailyResult, error)
}
