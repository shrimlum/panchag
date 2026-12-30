// Package auth validates OAuth2 M2M (client-credentials) access tokens.
package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// Claims are verified M2M token attributes safe to use downstream.
type Claims struct {
	Subject  string
	ClientID string
	Audience []string
}

// Validator verifies OAuth M2M access tokens.
type Validator interface {
	ValidateM2M(ctx context.Context, rawToken string) (Claims, error)
}

// Reason codes for auth failures (safe to log; never include the token).
var (
	ErrMissingBearer = errors.New("auth: missing bearer token")
	ErrInvalidToken  = errors.New("auth: invalid token")
	ErrNotM2M        = errors.New("auth: not an m2m token")
	ErrClientDenied  = errors.New("auth: client not allowed")
)

// Middleware returns a handler that requires a valid M2M Bearer token for API RPCs.
// Probe paths and the license notice are always public. If v is nil, auth is skipped.
func Middleware(v Validator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if v == nil || IsPublicPath(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}
			if !requiresAuth(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}
			raw, err := bearerToken(r.Header.Get("Authorization"))
			if err != nil {
				writeUnauthorized(w, "unauthorized")
				return
			}
			claims, err := v.ValidateM2M(r.Context(), raw)
			if err != nil {
				writeUnauthorized(w, "unauthorized")
				return
			}
			ctx := context.WithValue(r.Context(), claimsKey{}, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

type claimsKey struct{}

// ClaimsFromContext returns M2M claims if present.
func ClaimsFromContext(ctx context.Context) (Claims, bool) {
	c, ok := ctx.Value(claimsKey{}).(Claims)
	return c, ok
}

// IsPublicPath reports whether path is served without a token.
func IsPublicPath(path string) bool {
	switch path {
	case "/live", "/ready", "/health", "/panchang.v1.MetaService/GetLicense":
		return true
	default:
		return false
	}
}

// requiresAuth is true for Connect RPC procedures under /panchang.v1.*
func requiresAuth(path string) bool {
	return strings.HasPrefix(path, "/panchang.v1.")
}

func bearerToken(h string) (string, error) {
	const prefix = "Bearer "
	if len(h) < len(prefix) || !strings.EqualFold(h[:len(prefix)], prefix) {
		return "", ErrMissingBearer
	}
	tok := strings.TrimSpace(h[len(prefix):])
	if tok == "" {
		return "", ErrMissingBearer
	}
	return tok, nil
}

func writeUnauthorized(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("WWW-Authenticate", `Bearer realm="panchang", error="invalid_token"`)
	w.WriteHeader(http.StatusUnauthorized)
	_, _ = fmt.Fprintf(w, `{"error":%q}`, msg)
}
