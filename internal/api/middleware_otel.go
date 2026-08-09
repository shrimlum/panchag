//go:build otel

package api

import (
	"net/http"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

func maybeInstrumentHTTP(h http.Handler, enabled bool) http.Handler {
	if !enabled {
		return h
	}
	return otelhttp.NewHandler(h, "panchang-api",
		otelhttp.WithFilter(func(r *http.Request) bool {
			return !isProbePath(r.URL.Path)
		}),
	)
}
