package auth_test

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/shrimlum/panchang/internal/auth"
)

func TestOIDCValidatorAcceptsIssuerTrailingSlash(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	jwksSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := base64.RawURLEncoding.EncodeToString(key.N.Bytes())
		e := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes())
		_ = json.NewEncoder(w).Encode(map[string]any{
			"keys": []map[string]string{{
				"kty": "RSA", "kid": "test", "use": "sig", "alg": "RS256", "n": n, "e": e,
			}},
		})
	}))
	t.Cleanup(jwksSrv.Close)

	v, err := auth.NewOIDCValidator(auth.OIDCConfig{
		Issuer:           "https://auth.shrimlum.com",
		JWKSURL:          jwksSrv.URL,
		Audience:         "panchang-api",
		AllowedClients:   []string{"panchang-bff"},
		ClientClaim:      "azp",
		GTYClaim:         "gty",
		GTYValue:         "client-credentials",
		RejectEmailClaim: true,
		JWKSCacheTTL:     time.Minute,
		HTTPClient:       jwksSrv.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}

	now := time.Now()
	sign := func(iss string) string {
		tok := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
			"iss": iss,
			"aud": "panchang-api",
			"sub": "panchang-bff",
			"azp": "panchang-bff",
			"gty": "client-credentials",
			"iat": now.Unix(),
			"exp": now.Add(time.Hour).Unix(),
		})
		tok.Header["kid"] = "test"
		s, err := tok.SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}

	if _, err := v.ValidateM2M(t.Context(), sign("https://auth.shrimlum.com/")); err != nil {
		t.Fatalf("trailing slash issuer: %v", err)
	}
	if _, err := v.ValidateM2M(t.Context(), sign("https://auth.shrimlum.com")); err != nil {
		t.Fatalf("issuer without slash: %v", err)
	}
	if _, err := v.ValidateM2M(t.Context(), sign("https://other.example/")); err == nil {
		t.Fatal("expected error for a different issuer")
	}
}
