package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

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

func (v *OIDCValidator) downloadKeys(ctx context.Context) (map[string]any, string, error) {
	url, err := v.resolveJWKSURL(ctx)
	if err != nil {
		return nil, "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, "", err
	}
	res, err := v.http.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("auth: jwks fetch: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("auth: jwks status %d", res.StatusCode)
	}
	var set jwks
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&set); err != nil {
		return nil, "", fmt.Errorf("auth: jwks decode: %w", err)
	}
	keys, err := set.parse()
	if err != nil {
		return nil, "", err
	}
	return keys, url, nil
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
