package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

func (v *OIDCValidator) keyFor(ctx context.Context, kid string) (any, error) {
	if err := v.ensureKeys(ctx); err != nil {
		return nil, err
	}
	if k, ok := v.lookupKey(kid); ok {
		return k, nil
	}
	if kid == "" {
		return nil, fmt.Errorf("auth: kid required")
	}
	// Unknown kid: force one JWKS refresh per cache TTL window (key rotation).
	if v.tryForceRefresh(ctx) {
		if k, ok := v.lookupKey(kid); ok {
			return k, nil
		}
	}
	return nil, fmt.Errorf("auth: unknown kid %q", kid)
}

func (v *OIDCValidator) lookupKey(kid string) (any, bool) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if kid != "" {
		k, ok := v.keys[kid]
		return k, ok
	}
	// Single-key sets sometimes omit kid.
	if len(v.keys) == 1 {
		for _, k := range v.keys {
			return k, true
		}
	}
	return nil, false
}

func (v *OIDCValidator) tryForceRefresh(ctx context.Context) bool {
	v.mu.Lock()
	if !v.lastForcedRefresh.IsZero() && time.Since(v.lastForcedRefresh) < v.cfg.JWKSCacheTTL {
		v.mu.Unlock()
		return false
	}
	v.lastForcedRefresh = time.Now()
	v.mu.Unlock()
	return v.fetchKeys(ctx) == nil
}

func (v *OIDCValidator) ensureKeys(ctx context.Context) error {
	if v.keysFresh() {
		return nil
	}
	if err := v.fetchKeys(ctx); err != nil {
		if v.hasKeys() {
			return nil
		}
		return err
	}
	return nil
}

func (v *OIDCValidator) keysFresh() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.keys != nil && time.Since(v.keysAt) < v.cfg.JWKSCacheTTL
}

func (v *OIDCValidator) hasKeys() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.keys != nil
}

func (v *OIDCValidator) fetchKeys(ctx context.Context) error {
	v.fetchMu.Lock()
	defer v.fetchMu.Unlock()

	url, err := v.resolveJWKSURL(ctx)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	res, err := v.http.Do(req)
	if err != nil {
		return fmt.Errorf("auth: jwks fetch: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("auth: jwks status %d", res.StatusCode)
	}
	var set jwks
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&set); err != nil {
		return fmt.Errorf("auth: jwks decode: %w", err)
	}
	keys, err := set.parse()
	if err != nil {
		return err
	}
	v.mu.Lock()
	v.keys = keys
	v.keysAt = time.Now()
	v.jwksURL = url
	v.mu.Unlock()
	return nil
}

func (v *OIDCValidator) resolveJWKSURL(ctx context.Context) (string, error) {
	v.mu.Lock()
	cached := v.jwksURL
	v.mu.Unlock()
	if cached != "" {
		return cached, nil
	}
	if v.cfg.JWKSURL != "" {
		return v.cfg.JWKSURL, nil
	}
	disc := v.cfg.DiscoveryURL
	if disc == "" {
		disc = strings.TrimRight(v.cfg.Issuer, "/") + "/.well-known/openid-configuration"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, disc, nil)
	if err != nil {
		return "", err
	}
	res, err := v.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("auth: discovery: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("auth: discovery status %d", res.StatusCode)
	}
	var doc struct {
		JWKSURI string `json:"jwks_uri"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&doc); err != nil {
		return "", err
	}
	if doc.JWKSURI == "" {
		return "", fmt.Errorf("auth: discovery missing jwks_uri")
	}
	return doc.JWKSURI, nil
}
