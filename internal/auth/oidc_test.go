package auth_test

import (
	"context"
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

func TestOIDCValidatorM2M(t *testing.T) {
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
		Issuer:           "https://idp.example",
		JWKSURL:          jwksSrv.URL,
		Audience:         "panchang-api",
		AllowedClients:   []string{"test-client"},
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

	sign := func(claims jwt.MapClaims) string {
		tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
		tok.Header["kid"] = "test"
		s, err := tok.SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return s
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

	t.Run("valid", func(t *testing.T) {
		c, err := v.ValidateM2M(t.Context(), sign(clone(base)))
		if err != nil {
			t.Fatal(err)
		}
		if c.ClientID != "test-client" {
			t.Fatalf("%+v", c)
		}
	})
	t.Run("wrong aud", func(t *testing.T) {
		cl := clone(base)
		cl["aud"] = "other"
		if _, err := v.ValidateM2M(t.Context(), sign(cl)); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("expired", func(t *testing.T) {
		cl := clone(base)
		cl["exp"] = now.Add(-time.Hour).Unix()
		if _, err := v.ValidateM2M(t.Context(), sign(cl)); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("client denied", func(t *testing.T) {
		cl := clone(base)
		cl["azp"] = "evil"
		cl["sub"] = "evil"
		if _, err := v.ValidateM2M(t.Context(), sign(cl)); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("user email", func(t *testing.T) {
		cl := clone(base)
		cl["email"] = "user@example.com"
		if _, err := v.ValidateM2M(t.Context(), sign(cl)); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("wrong gty", func(t *testing.T) {
		cl := clone(base)
		cl["gty"] = "password"
		if _, err := v.ValidateM2M(t.Context(), sign(cl)); err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestMiddleware(t *testing.T) {
	stub := stubValidator{}
	h := auth.Middleware(stub)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))

	t.Run("public live", func(t *testing.T) {
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/live", nil))
		if rr.Code != 200 {
			t.Fatal(rr.Code)
		}
	})
	t.Run("connect missing token", func(t *testing.T) {
		rr := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/panchang.v1.PanchangService/GetDaily", nil)
		req.Header.Set("Content-Type", "application/json")
		h.ServeHTTP(rr, req)
		if rr.Code != 401 {
			t.Fatal(rr.Code)
		}
	})
	t.Run("license public", func(t *testing.T) {
		rr := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/panchang.v1.MetaService/GetLicense", nil)
		req.Header.Set("Content-Type", "application/json")
		h.ServeHTTP(rr, req)
		if rr.Code != 200 {
			t.Fatal(rr.Code)
		}
	})
	t.Run("connect with bearer", func(t *testing.T) {
		rr := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/panchang.v1.MetaService/GetLicense", nil)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer tok")
		h.ServeHTTP(rr, req)
		if rr.Code != 200 {
			t.Fatal(rr.Code)
		}
	})
}

type stubValidator struct{}

func (stubValidator) ValidateM2M(ctx context.Context, rawToken string) (auth.Claims, error) {
	return auth.Claims{ClientID: "test-client"}, nil
}

func clone(m jwt.MapClaims) jwt.MapClaims {
	out := jwt.MapClaims{}
	for k, v := range m {
		out[k] = v
	}
	return out
}
