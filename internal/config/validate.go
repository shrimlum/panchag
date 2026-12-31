package config

import (
	"fmt"
	"strings"
)

func (c Config) validate() error {
	if c.MaxBodyBytes <= 0 {
		return fmt.Errorf("config: HTTP_MAX_BODY_BYTES must be > 0")
	}
	if c.MaxInflight <= 0 {
		return fmt.Errorf("config: HTTP_MAX_INFLIGHT must be > 0")
	}
	if c.MaxRangeDays <= 0 {
		return fmt.Errorf("config: API_MAX_RANGE_DAYS must be > 0")
	}
	if c.CacheMaxEntries <= 0 {
		return fmt.Errorf("config: CACHE_MAX_ENTRIES must be > 0")
	}
	if c.RequireSwiss && c.SEEphePath == "" {
		return fmt.Errorf("config: REQUIRE_SWISS requires SE_EPHE_PATH")
	}
	if c.AuthDisabled {
		if !c.AllowInsecureAuthDisabled {
			return fmt.Errorf("config: AUTH_DISABLED=true requires ALLOW_INSECURE_AUTH_DISABLED=true (dev/smoke only)")
		}
		return nil
	}
	if c.OIDCIssuer == "" {
		return fmt.Errorf("config: OIDC_ISSUER required when AUTH_DISABLED is false")
	}
	if c.APIAudience == "" {
		return fmt.Errorf("config: API_AUDIENCE required when AUTH_DISABLED is false")
	}
	if len(c.APIAllowedClients) == 0 {
		return fmt.Errorf("config: API_ALLOWED_CLIENTS required when AUTH_DISABLED is false")
	}
	if c.AuthM2MGTYClaim == "" && !c.AuthM2MSubEqualsClient {
		return fmt.Errorf("config: set AUTH_M2M_GTY_CLAIM or AUTH_M2M_SUB_EQUALS_CLIENT=true for M2M policy")
	}
	if err := c.validateOIDCURLs(); err != nil {
		return err
	}
	return nil
}

func (c Config) validateOIDCURLs() error {
	urls := []struct {
		name string
		val  string
	}{
		{"OIDC_ISSUER", c.OIDCIssuer},
		{"OIDC_JWKS_URL", c.OIDCJWKSURL},
		{"OIDC_DISCOVERY_URL", c.OIDCDiscoveryURL},
	}
	for _, u := range urls {
		if u.val == "" {
			continue
		}
		if strings.HasPrefix(u.val, "https://") {
			continue
		}
		if strings.HasPrefix(u.val, "http://") {
			if c.AllowInsecureOIDCHTTP {
				continue
			}
			return fmt.Errorf("config: %s must be https:// (set ALLOW_INSECURE_OIDC_HTTP=true for local mocks)", u.name)
		}
		return fmt.Errorf("config: %s must be an absolute http(s) URL", u.name)
	}
	return nil
}
