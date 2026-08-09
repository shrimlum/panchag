//go:build otel

package places

import (
	"net/http"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

func httpTransport() http.RoundTripper {
	return otelhttp.NewTransport(http.DefaultTransport)
}
