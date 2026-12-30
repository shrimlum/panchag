// Package config loads and validates API process settings from the environment.
package config

import "time"

// Config holds all process tunables. Load once at startup; inject into wiring.
type Config struct {
	HTTPAddr string

	AuthDisabled              bool
	AllowInsecureAuthDisabled bool
	AllowInsecureOIDCHTTP     bool
	OIDCIssuer                string
	OIDCJWKSURL               string
	OIDCDiscoveryURL          string
	APIAudience               string
	APIAllowedClients         []string
	AuthM2MClientClaim        string
	AuthM2MGTYClaim           string
	AuthM2MGTYValue           string
	AuthM2MSubEqualsClient    bool
	AuthM2MRejectEmail        bool
	AuthJWKSCache             time.Duration

	RequireSwiss bool
	SEEphePath   string

	ReadHeaderTimeout time.Duration
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	ShutdownTimeout   time.Duration
	RequestTimeout    time.Duration
	MaxBodyBytes      int64
	MaxInflight       int
	MaxRangeDays      int
	RateLimitPerMin   int

	CacheTTL        time.Duration
	CacheMaxEntries int

	RedisURL            string
	RedisClusterAddrs   string
	ComputeCacheEnabled bool
	ComputeCacheTTL     time.Duration
	RedisDialTimeout    time.Duration

	FestivalRules    string
	FestivalRulesDir string

	ElectionalRules    string
	ElectionalRulesDir string

	NominatimUserAgent string
	NominatimTimeout   time.Duration

	OTelEnabled     bool
	OTelServiceName string
	OTelEndpoint    string // host:port for OTLP HTTP
	OTelInsecure    bool
}

// LogAttrs returns non-secret fields safe for startup logging.
func (c Config) LogAttrs() []any {
	return []any{
		"http_addr", c.HTTPAddr,
		"auth_disabled", c.AuthDisabled,
		"oidc_issuer", c.OIDCIssuer,
		"api_audience", c.APIAudience,
		"allowed_clients", len(c.APIAllowedClients),
		"require_swiss", c.RequireSwiss,
		"se_ephe_set", c.SEEphePath != "",
		"max_range_days", c.MaxRangeDays,
		"max_body_bytes", c.MaxBodyBytes,
		"max_inflight", c.MaxInflight,
		"request_timeout", c.RequestTimeout.String(),
		"cache_ttl", c.CacheTTL.String(),
		"compute_cache_enabled", c.ComputeCacheEnabled,
		"compute_cache_ttl", c.ComputeCacheTTL.String(),
		"redis_url_set", c.RedisURL != "",
		"redis_cluster_nodes", len(splitCSV(c.RedisClusterAddrs)),
		"otel_enabled", c.OTelEnabled,
		"otel_service", c.OTelServiceName,
		"otel_endpoint", c.OTelEndpoint,
	}
}
