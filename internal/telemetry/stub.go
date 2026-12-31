//go:build !otel

package telemetry

import (
	"context"
	"fmt"
)

// Config controls OpenTelemetry setup (from process env).
type Config struct {
	Enabled        bool
	ServiceName    string
	ServiceVersion string
	Endpoint       string
	Insecure       bool
}

// Setup is a no-op unless Enabled; then it errors so operators rebuild with -tags otel.
func Setup(_ context.Context, cfg Config) (func(context.Context) error, error) {
	if cfg.Enabled {
		return nil, fmt.Errorf("telemetry: OTEL_ENABLED but binary built without -tags otel")
	}
	return func(context.Context) error { return nil }, nil
}
