package config

import (
	"os"
	"strings"
	"time"
)

// Load reads environment variables, applies defaults, and validates.
func Load() (Config, error) {
	c := Config{
		HTTPAddr:           envOr("HTTP_ADDR", ":8080"),
		OIDCIssuer:         strings.TrimRight(os.Getenv("OIDC_ISSUER"), "/"),
		OIDCJWKSURL:        os.Getenv("OIDC_JWKS_URL"),
		OIDCDiscoveryURL:   os.Getenv("OIDC_DISCOVERY_URL"),
		APIAudience:        os.Getenv("API_AUDIENCE"),
		AuthM2MClientClaim: envOr("AUTH_M2M_CLIENT_CLAIM", "azp"),
		AuthM2MGTYClaim:    envOr("AUTH_M2M_GTY_CLAIM", "gty"),
		AuthM2MGTYValue:    envOr("AUTH_M2M_GTY_VALUE", "client-credentials"),
		SEEphePath:         os.Getenv("SE_EPHE_PATH"),
		FestivalRules:      os.Getenv("FESTIVAL_RULES"),
		FestivalRulesDir:   envOr("FESTIVAL_RULES_DIR", "data/festivals"),
		ElectionalRules:    os.Getenv("ELECTIONAL_RULES"),
		ElectionalRulesDir: envOr("ELECTIONAL_RULES_DIR", "data/electional"),
		NominatimUserAgent: envOr("NOMINATIM_USER_AGENT", "Mangalmiti/1.0 (https://mangalmiti.com; Shrimlum LLC)"),
		OTelServiceName:    envOr("OTEL_SERVICE_NAME", "panchang-api"),
		OTelEndpoint:       os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"),
	}

	var err error
	if c.AuthDisabled, err = envBool("AUTH_DISABLED", false); err != nil {
		return Config{}, err
	}
	if c.AllowInsecureAuthDisabled, err = envBool("ALLOW_INSECURE_AUTH_DISABLED", false); err != nil {
		return Config{}, err
	}
	if c.AllowInsecureOIDCHTTP, err = envBool("ALLOW_INSECURE_OIDC_HTTP", false); err != nil {
		return Config{}, err
	}
	if c.RequireSwiss, err = envBool("REQUIRE_SWISS", false); err != nil {
		return Config{}, err
	}
	if c.AuthM2MRejectEmail, err = envBool("AUTH_M2M_REJECT_EMAIL_CLAIM", true); err != nil {
		return Config{}, err
	}
	if c.OTelEnabled, err = envBool("OTEL_ENABLED", false); err != nil {
		return Config{}, err
	}
	if c.OTelInsecure, err = envBool("OTEL_EXPORTER_OTLP_INSECURE", true); err != nil {
		return Config{}, err
	}

	if c.AuthJWKSCache, err = envSeconds("AUTH_JWKS_CACHE_SECONDS", 300); err != nil {
		return Config{}, err
	}
	if c.ReadHeaderTimeout, err = envSeconds("HTTP_READ_HEADER_TIMEOUT_SECONDS", 5); err != nil {
		return Config{}, err
	}
	if c.ReadTimeout, err = envSeconds("HTTP_READ_TIMEOUT_SECONDS", 15); err != nil {
		return Config{}, err
	}
	if c.WriteTimeout, err = envSeconds("HTTP_WRITE_TIMEOUT_SECONDS", 120); err != nil {
		return Config{}, err
	}
	if c.IdleTimeout, err = envSeconds("HTTP_IDLE_TIMEOUT_SECONDS", 60); err != nil {
		return Config{}, err
	}
	if c.ShutdownTimeout, err = envSeconds("HTTP_SHUTDOWN_TIMEOUT_SECONDS", 15); err != nil {
		return Config{}, err
	}
	if c.RequestTimeout, err = envSeconds("HTTP_REQUEST_TIMEOUT_SECONDS", 90); err != nil {
		return Config{}, err
	}
	if c.NominatimTimeout, err = envSeconds("NOMINATIM_TIMEOUT_SECONDS", 15); err != nil {
		return Config{}, err
	}

	if c.MaxBodyBytes, err = envInt64("HTTP_MAX_BODY_BYTES", 65536); err != nil {
		return Config{}, err
	}
	if c.MaxInflight, err = envInt("HTTP_MAX_INFLIGHT", 64); err != nil {
		return Config{}, err
	}
	if c.MaxRangeDays, err = envInt("API_MAX_RANGE_DAYS", 366); err != nil {
		return Config{}, err
	}
	if c.RateLimitPerMin, err = envInt("HTTP_RATE_LIMIT_PER_MIN", 0); err != nil {
		return Config{}, err
	}
	if c.CacheMaxEntries, err = envInt("CACHE_MAX_ENTRIES", 2048); err != nil {
		return Config{}, err
	}

	cacheSec, err := envInt("CACHE_TTL_SECONDS", 60)
	if err != nil {
		return Config{}, err
	}
	if cacheSec > 0 {
		c.CacheTTL = time.Duration(cacheSec) * time.Second
	}

	c.RedisURL = os.Getenv("REDIS_URL")
	c.RedisClusterAddrs = os.Getenv("REDIS_CLUSTER_ADDRS")
	if c.ComputeCacheEnabled, err = envBool("COMPUTE_CACHE_ENABLED", c.RedisURL != "" || c.RedisClusterAddrs != ""); err != nil {
		return Config{}, err
	}
	computeSec, err := envInt("COMPUTE_CACHE_TTL_SECONDS", 86400)
	if err != nil {
		return Config{}, err
	}
	if computeSec > 0 {
		c.ComputeCacheTTL = time.Duration(computeSec) * time.Second
	}
	if c.RedisDialTimeout, err = envSeconds("REDIS_DIAL_TIMEOUT_SECONDS", 2); err != nil {
		return Config{}, err
	}

	c.APIAllowedClients = splitCSV(os.Getenv("API_ALLOWED_CLIENTS"))

	// Sub==client default: true when gty claim is disabled (empty), else false.
	subDefault := c.AuthM2MGTYClaim == ""
	if c.AuthM2MSubEqualsClient, err = envBool("AUTH_M2M_SUB_EQUALS_CLIENT", subDefault); err != nil {
		return Config{}, err
	}

	if err := c.validate(); err != nil {
		return Config{}, err
	}
	return c, nil
}
