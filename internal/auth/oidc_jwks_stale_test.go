package auth_test

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/shrimlum/panchang/internal/auth"
)

func TestOIDCValidatorServesStaleKeysDuringSlowRefresh(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	var hits atomic.Int32
	jwksSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := hits.Add(1)
		if n > 1 {
			time.Sleep(300 * time.Millisecond)
			http.Error(w, "slow", http.StatusServiceUnavailable)
			return
		}
		writeRSAJWKS(w, key, "live")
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
		JWKSCacheTTL:   20 * time.Millisecond,
		HTTPClient:     jwksSrv.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	tok := signM2M(t, key, "live")
	if _, err := v.ValidateM2M(t.Context(), tok); err != nil {
		t.Fatal(err)
	}
	time.Sleep(30 * time.Millisecond)

	start := time.Now()
	var wg sync.WaitGroup
	errCh := make(chan error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := v.ValidateM2M(t.Context(), tok)
			errCh <- err
		}()
	}
	wg.Wait()
	close(errCh)
	if time.Since(start) > 200*time.Millisecond {
		t.Fatalf("stale JWKS refresh blocked requests for %s", time.Since(start))
	}
	for err := range errCh {
		if err != nil {
			t.Fatalf("stale keys should still validate: %v", err)
		}
	}
}

func TestJWKSParseSkipsUnsupportedKeys(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	jwksSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := base64.RawURLEncoding.EncodeToString(key.N.Bytes())
		e := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes())
		_ = json.NewEncoder(w).Encode(map[string]any{
			"keys": []map[string]string{
				{"kty": "OKP", "kid": "skip", "use": "sig"},
				{"kty": "RSA", "kid": "live", "use": "sig", "alg": "RS256", "n": n, "e": e},
			},
		})
	}))
	t.Cleanup(jwksSrv.Close)
	v, err := auth.NewOIDCValidator(auth.OIDCConfig{
		Issuer: "https://idp.example", JWKSURL: jwksSrv.URL, Audience: "panchang-api",
		AllowedClients: []string{"test-client"}, ClientClaim: "azp", GTYClaim: "gty",
		GTYValue: "client-credentials", JWKSCacheTTL: time.Minute, HTTPClient: jwksSrv.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := v.ValidateM2M(t.Context(), signM2M(t, key, "live")); err != nil {
		t.Fatal(err)
	}
}

func writeRSAJWKS(w http.ResponseWriter, key *rsa.PrivateKey, kid string) {
	n := base64.RawURLEncoding.EncodeToString(key.N.Bytes())
	e := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes())
	_ = json.NewEncoder(w).Encode(map[string]any{
		"keys": []map[string]string{{
			"kty": "RSA", "kid": kid, "use": "sig", "alg": "RS256", "n": n, "e": e,
		}},
	})
}

func signM2M(t *testing.T, key *rsa.PrivateKey, kid string) string {
	t.Helper()
	now := time.Now()
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"iss": "https://idp.example", "aud": "panchang-api", "sub": "test-client",
		"azp": "test-client", "gty": "client-credentials",
		"iat": now.Unix(), "exp": now.Add(time.Hour).Unix(),
	})
	tok.Header["kid"] = kid
	s, err := tok.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
