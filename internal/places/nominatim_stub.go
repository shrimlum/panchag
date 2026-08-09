//go:build !otel

package places

import "net/http"

func httpTransport() http.RoundTripper {
	return http.DefaultTransport
}
