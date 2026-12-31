package auth_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/shrimlum/panchang/internal/auth"
)

// fakeJWKS is a JWKS endpoint whose key, delay, and status can change mid-test.
type fakeJWKS struct {
	mu    sync.Mutex
	key   *rsa.PrivateKey
	kid   string
	delay time.Duration
	down  bool
	hits  int
}

func (f *fakeJWKS) set(change func(*fakeJWKS)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	change(f)
}

func (f *fakeJWKS) hitCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.hits
}

func (f *fakeJWKS) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	f.mu.Lock()
	f.hits++
	key, kid, delay, down := f.key, f.kid, f.delay, f.down
	f.mu.Unlock()
	time.Sleep(delay)
	if down {
		http.Error(w, "down", http.StatusServiceUnavailable)
		return
	}
	writeRSAJWKS(w, key, kid)
}

func newKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func validatorFor(t *testing.T, f *fakeJWKS, ttl time.Duration) *auth.OIDCValidator {
	t.Helper()
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	v, err := auth.NewOIDCValidator(auth.OIDCConfig{
		Issuer: "https://idp.example", JWKSURL: srv.URL, Audience: "panchang-api",
		AllowedClients: []string{"test-client"}, ClientClaim: "azp", GTYClaim: "gty",
		GTYValue: "client-credentials", JWKSCacheTTL: ttl, HTTPClient: srv.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestRotationAfterExpiryAcceptsConcurrentNewTokens(t *testing.T) {
	oldKey, next := newKey(t), newKey(t)
	f := &fakeJWKS{key: oldKey, kid: "old"}
	v := validatorFor(t, f, 500*time.Millisecond)
	if _, err := v.ValidateM2M(t.Context(), signM2M(t, oldKey, "old")); err != nil {
		t.Fatal(err)
	}
	time.Sleep(550 * time.Millisecond)
	f.set(func(f *fakeJWKS) { f.key, f.kid, f.delay = next, "next", 100*time.Millisecond })

	tok := signM2M(t, next, "next")
	errs := make(chan error, 10)
	for range cap(errs) {
		go func() {
			_, err := v.ValidateM2M(context.Background(), tok)
			errs <- err
		}()
	}
	for range cap(errs) {
		if err := <-errs; err != nil {
			t.Errorf("valid token rejected during rotation: %v", err)
		}
	}
	if n := f.hitCount(); n > 3 {
		t.Errorf("jwks hits=%d; concurrent requests should share a refresh", n)
	}
}

func TestCanceledCallerDoesNotFailKeyRefresh(t *testing.T) {
	oldKey, next := newKey(t), newKey(t)
	f := &fakeJWKS{key: oldKey, kid: "old"}
	v := validatorFor(t, f, time.Minute)
	if _, err := v.ValidateM2M(t.Context(), signM2M(t, oldKey, "old")); err != nil {
		t.Fatal(err)
	}
	f.set(func(f *fakeJWKS) { f.key, f.kid, f.delay = next, "next", 150*time.Millisecond })

	tok := signM2M(t, next, "next")
	ctx, cancel := context.WithCancel(context.Background())
	first := make(chan struct{})
	go func() {
		defer close(first)
		_, _ = v.ValidateM2M(ctx, tok)
	}()
	time.Sleep(50 * time.Millisecond)
	cancel()
	if _, err := v.ValidateM2M(t.Context(), tok); err != nil {
		t.Fatalf("second caller failed after the first disconnected: %v", err)
	}
	<-first
}

func TestFailedForcedRefreshDoesNotLockOutNewKey(t *testing.T) {
	oldKey, next := newKey(t), newKey(t)
	f := &fakeJWKS{key: oldKey, kid: "old"}
	v := validatorFor(t, f, 2*time.Second)
	if _, err := v.ValidateM2M(t.Context(), signM2M(t, oldKey, "old")); err != nil {
		t.Fatal(err)
	}
	f.set(func(f *fakeJWKS) { f.down = true })
	tok := signM2M(t, next, "next")
	for range 5 {
		if _, err := v.ValidateM2M(t.Context(), tok); err == nil {
			t.Fatal("unknown key accepted while JWKS is down")
		}
	}
	if n := f.hitCount(); n > 3 {
		t.Fatalf("jwks hits=%d; failures should back off", n)
	}
	f.set(func(f *fakeJWKS) { f.key, f.kid, f.down = next, "next", false })
	time.Sleep(300 * time.Millisecond)
	if _, err := v.ValidateM2M(t.Context(), tok); err != nil {
		t.Fatalf("one failed refresh locked out the new key: %v", err)
	}
}
