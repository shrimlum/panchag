package auth_test

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/shrimlum/panchang/internal/auth"
)

func TestOIDCValidatorJWKSRefreshOnUnknownKid(t *testing.T) {
	oldKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	newKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	var fetches atomic.Int32
	var serveNew atomic.Bool
	jwksSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fetches.Add(1)
		key := oldKey
		kid := "old"
		if serveNew.Load() {
			key = newKey
			kid = "new"
		}
		n := base64.RawURLEncoding.EncodeToString(key.N.Bytes())
		e := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes())
		_ = json.NewEncoder(w).Encode(map[string]any{
			"keys": []map[string]string{{
				"kty": "RSA", "kid": kid, "use": "sig", "alg": "RS256", "n": n, "e": e,
			}},
		})
	}))
	t.Cleanup(jwksSrv.Close)

	v, err := auth.NewOIDCValidator(auth.OIDCConfig{
		Issuer:         "https://idp.example",
		JWKSURL:        jwksSrv.URL,
		Audience:       "panchang-api",
		AllowedClients: []string{"test-client"},
		ClientClaim:    "azp",
		GTYClaim:       "gty",
		GTYValue:       "client-credentials",
		JWKSCacheTTL:   time.Minute,
		HTTPClient:     jwksSrv.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}

	now := time.Now()
	base := jwt.MapClaims{
		"iss": "https://idp.example",
		"aud": "panchang-api",
		"sub": "test-client",
		"azp": "test-client",
		"gty": "client-credentials",
		"iat": now.Unix(),
		"exp": now.Add(time.Hour).Unix(),
	}
	sign := func(key *rsa.PrivateKey, kid string, claims jwt.MapClaims) string {
		tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
		tok.Header["kid"] = kid
		s, err := tok.SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}

	// Prime cache with old key.
	if _, err := v.ValidateM2M(t.Context(), sign(oldKey, "old", clone(base))); err != nil {
		t.Fatal(err)
	}
	if fetches.Load() != 1 {
		t.Fatalf("fetches=%d", fetches.Load())
	}

	// Rotate: JWKS now serves new kid; token uses new kid.
	serveNew.Store(true)
	if _, err := v.ValidateM2M(t.Context(), sign(newKey, "new", clone(base))); err != nil {
		t.Fatalf("expected refresh success: %v", err)
	}
	if fetches.Load() != 2 {
		t.Fatalf("fetches after rotation=%d", fetches.Load())
	}

	// Unknown kid after forced refresh within TTL must not hammer JWKS again.
	before := fetches.Load()
	if _, err := v.ValidateM2M(t.Context(), sign(newKey, "missing", clone(base))); err == nil {
		t.Fatal("expected unknown kid error")
	}
	if fetches.Load() != before {
		t.Fatalf("unexpected refetch storm fetches=%d before=%d", fetches.Load(), before)
	}
}

func TestOIDCValidatorKeepsKeysWhenRefreshFails(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	var fail atomic.Bool
	jwksSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if fail.Load() {
			http.Error(w, "down", http.StatusServiceUnavailable)
			return
		}
		n := base64.RawURLEncoding.EncodeToString(key.N.Bytes())
		e := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes())
		_ = json.NewEncoder(w).Encode(map[string]any{
			"keys": []map[string]string{{
				"kty": "RSA", "kid": "live", "use": "sig", "alg": "RS256", "n": n, "e": e,
			}},
		})
	}))
	t.Cleanup(jwksSrv.Close)

	v, err := auth.NewOIDCValidator(auth.OIDCConfig{
		Issuer:         "https://idp.example",
		JWKSURL:        jwksSrv.URL,
		Audience:       "panchang-api",
		AllowedClients: []string{"test-client"},
		ClientClaim:    "azp",
		GTYClaim:       "gty",
		GTYValue:       "client-credentials",
		JWKSCacheTTL:   time.Minute,
		HTTPClient:     jwksSrv.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}

	now := time.Now()
	claims := jwt.MapClaims{
		"iss": "https://idp.example",
		"aud": "panchang-api",
		"sub": "test-client",
		"azp": "test-client",
		"gty": "client-credentials",
		"iat": now.Unix(),
		"exp": now.Add(time.Hour).Unix(),
	}
	sign := func(kid string) string {
		tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
		tok.Header["kid"] = kid
		s, err := tok.SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}

	if _, err := v.ValidateM2M(t.Context(), sign("live")); err != nil {
		t.Fatal(err)
	}
	fail.Store(true)
	if _, err := v.ValidateM2M(t.Context(), sign("rotated")); err == nil {
		t.Fatal("expected unknown kid during outage")
	}
	if _, err := v.ValidateM2M(t.Context(), sign("live")); err != nil {
		t.Fatalf("cached key should still validate during JWKS outage: %v", err)
	}
}
