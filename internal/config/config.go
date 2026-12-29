// Package config loads and validates API process settings from the environment.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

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

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func envBool(k string, def bool) (bool, error) {
	v := os.Getenv(k)
	if v == "" {
		return def, nil
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return false, fmt.Errorf("config: %s: %w", k, err)
	}
	return b, nil
}

func envInt(k string, def int) (int, error) {
	v := os.Getenv(k)
	if v == "" {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("config: %s: %w", k, err)
	}
	return n, nil
}

func envInt64(k string, def int64) (int64, error) {
	v := os.Getenv(k)
	if v == "" {
		return def, nil
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("config: %s: %w", k, err)
	}
	return n, nil
}

func envSeconds(k string, defSec int) (time.Duration, error) {
	n, err := envInt(k, defSec)
	if err != nil {
		return 0, err
	}
	if n < 0 {
		return 0, fmt.Errorf("config: %s must be >= 0", k)
	}
	return time.Duration(n) * time.Second, nil
}

func splitCSV(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
