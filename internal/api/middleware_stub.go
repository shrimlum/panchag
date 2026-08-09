//go:build !otel

package api

import "net/http"

func maybeInstrumentHTTP(h http.Handler, _ bool) http.Handler {
	return h
}
