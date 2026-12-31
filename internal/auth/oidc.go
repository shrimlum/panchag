package auth

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/shrimlum/panchang/internal/config"
)

// OIDCConfig configures JWKS-backed M2M validation.
type OIDCConfig struct {
	Issuer           string
	JWKSURL          string
	DiscoveryURL     string
	Audience         string
	AllowedClients   []string
	ClientClaim      string
	GTYClaim         string
	GTYValue         string
	SubEqualsClient  bool
	RejectEmailClaim bool
	JWKSCacheTTL     time.Duration
	HTTPClient       *http.Client
}

// FromConfig maps process config into OIDCConfig.
func FromConfig(c config.Config) OIDCConfig {
	return OIDCConfig{
		Issuer:           c.OIDCIssuer,
		JWKSURL:          c.OIDCJWKSURL,
		DiscoveryURL:     c.OIDCDiscoveryURL,
		Audience:         c.APIAudience,
		AllowedClients:   append([]string(nil), c.APIAllowedClients...),
		ClientClaim:      c.AuthM2MClientClaim,
		GTYClaim:         c.AuthM2MGTYClaim,
		GTYValue:         c.AuthM2MGTYValue,
		SubEqualsClient:  c.AuthM2MSubEqualsClient,
		RejectEmailClaim: c.AuthM2MRejectEmail,
		JWKSCacheTTL:     c.AuthJWKSCache,
	}
}

// OIDCValidator validates RS/ES JWTs via JWKS and M2M claim policy.
type OIDCValidator struct {
	cfg               OIDCConfig
	allowed           map[string]struct{}
	http              *http.Client
	mu                sync.Mutex
	fetchMu           sync.Mutex
	keys              map[string]any
	keysAt            time.Time
	lastForcedRefresh time.Time
	jwksURL           string
	refreshing        bool
	lastFetchFail     time.Time
}

// NewOIDCValidator constructs a validator. JWKS URL may be empty (resolved via discovery).
func NewOIDCValidator(cfg OIDCConfig) (*OIDCValidator, error) {
	if cfg.Issuer == "" || cfg.Audience == "" || len(cfg.AllowedClients) == 0 {
		return nil, fmt.Errorf("auth: issuer, audience, and allowed clients required")
	}
	if cfg.ClientClaim == "" {
		cfg.ClientClaim = "azp"
	}
	if cfg.JWKSCacheTTL <= 0 {
		cfg.JWKSCacheTTL = 5 * time.Minute
	}
	hc := cfg.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: 10 * time.Second}
	}
	allowed := make(map[string]struct{}, len(cfg.AllowedClients))
	for _, c := range cfg.AllowedClients {
		allowed[c] = struct{}{}
	}
	return &OIDCValidator{
		cfg:     cfg,
		allowed: allowed,
		http:    hc,
		jwksURL: cfg.JWKSURL,
	}, nil
}

// ValidateM2M implements Validator.
func (v *OIDCValidator) ValidateM2M(ctx context.Context, rawToken string) (Claims, error) {
	parser := jwt.NewParser(
		jwt.WithValidMethods([]string{"RS256", "RS384", "RS512", "ES256", "ES384", "ES512"}),
		jwt.WithAudience(v.cfg.Audience),
		jwt.WithExpirationRequired(),
	)
	tok, err := parser.Parse(rawToken, func(t *jwt.Token) (any, error) {
		kid, _ := t.Header["kid"].(string)
		return v.keyFor(ctx, kid)
	})
	if err != nil || !tok.Valid {
		return Claims{}, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}
	mc, ok := tok.Claims.(jwt.MapClaims)
	if !ok {
		return Claims{}, ErrInvalidToken
	}
	if !issuerMatches(claimString(mc, "iss"), v.cfg.Issuer) {
		return Claims{}, fmt.Errorf("%w: issuer", ErrInvalidToken)
	}
	clientID := claimString(mc, v.cfg.ClientClaim)
	if clientID == "" && v.cfg.ClientClaim == "azp" {
		clientID = claimString(mc, "client_id")
	}
	if clientID == "" {
		return Claims{}, fmt.Errorf("%w: missing client claim", ErrNotM2M)
	}
	if _, ok := v.allowed[clientID]; !ok {
		return Claims{}, ErrClientDenied
	}
	if err := v.checkM2MShape(mc, clientID); err != nil {
		return Claims{}, err
	}
	sub, _ := mc.GetSubject()
	aud, _ := mc.GetAudience()
	return Claims{Subject: sub, ClientID: clientID, Audience: aud}, nil
}

func (v *OIDCValidator) checkM2MShape(mc jwt.MapClaims, clientID string) error {
	if v.cfg.GTYClaim != "" {
		gty := claimString(mc, v.cfg.GTYClaim)
		if gty != v.cfg.GTYValue {
			return fmt.Errorf("%w: grant type", ErrNotM2M)
		}
	}
	if v.cfg.RejectEmailClaim {
		if email := claimString(mc, "email"); email != "" {
			return fmt.Errorf("%w: email claim", ErrNotM2M)
		}
	}
	if v.cfg.SubEqualsClient {
		sub, _ := mc.GetSubject()
		if sub != clientID {
			return fmt.Errorf("%w: sub != client", ErrNotM2M)
		}
	}
	return nil
}

func claimString(mc jwt.MapClaims, key string) string {
	v, ok := mc[key]
	if !ok || v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	default:
		return fmt.Sprint(t)
	}
}
