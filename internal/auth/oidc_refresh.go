package auth

import (
	"context"
	"errors"
	"fmt"
	"time"
)

const (
	fetchTimeout    = 10 * time.Second
	maxFetchBackoff = 2 * time.Second
	// Keys older than this many TTLs are refreshed before use, not in the background.
	staleLimitTTLs = 3
)

var errFetchBackoff = errors.New("auth: jwks fetch failed recently")

func (v *OIDCValidator) keyFor(ctx context.Context, kid string) (any, error) {
	if err := v.ensureKeys(ctx); err != nil {
		return nil, err
	}
	if k, ok := v.lookupKey(kid); ok {
		return k, nil
	}
	if kid == "" {
		return nil, fmt.Errorf("auth: kid required")
	}
	if k, ok := v.refreshForKid(ctx, kid); ok {
		return k, nil
	}
	return nil, fmt.Errorf("auth: unknown kid %q", kid)
}

// ensureKeys loads keys on first use and keeps them fresh afterwards.
func (v *OIDCValidator) ensureKeys(ctx context.Context) error {
	v.mu.Lock()
	loaded, age, failed := v.keys != nil, time.Since(v.keysAt), !v.lastFetchFail.IsZero()
	v.mu.Unlock()
	switch {
	case !loaded:
		return v.refreshIfExpired(ctx)
	case age < v.cfg.JWKSCacheTTL:
		return nil
	case age >= staleLimitTTLs*v.cfg.JWKSCacheTTL && !failed:
		// Idle for a long time: a key may have been withdrawn. If this fetch fails,
		// treat it as an outage and keep serving the keys we have.
		_ = v.refreshIfExpired(ctx)
		return nil
	default:
		v.refreshKeysAsync()
		return nil
	}
}

// refreshForKid handles key rotation. Callers queue on fetchMu, so those arriving
// during a fetch use its result. Successful forced refreshes are limited to one per TTL.
func (v *OIDCValidator) refreshForKid(ctx context.Context, kid string) (any, bool) {
	v.fetchMu.Lock()
	defer v.fetchMu.Unlock()
	if k, ok := v.lookupKey(kid); ok {
		return k, true
	}
	v.mu.Lock()
	limited := !v.lastForcedRefresh.IsZero() && time.Since(v.lastForcedRefresh) < v.cfg.JWKSCacheTTL
	limited = limited || v.failedRecentlyLocked()
	v.mu.Unlock()
	if limited || v.fetchKeys(ctx) != nil {
		return nil, false
	}
	v.mu.Lock()
	v.lastForcedRefresh = time.Now()
	v.mu.Unlock()
	return v.lookupKey(kid)
}

func (v *OIDCValidator) refreshKeysAsync() {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.refreshing || v.failedRecentlyLocked() {
		return
	}
	v.refreshing = true
	go func() {
		_ = v.refreshIfExpired(context.Background())
		v.mu.Lock()
		v.refreshing = false
		v.mu.Unlock()
	}()
}

func (v *OIDCValidator) refreshIfExpired(ctx context.Context) error {
	v.fetchMu.Lock()
	defer v.fetchMu.Unlock()
	v.mu.Lock()
	fresh := v.keys != nil && time.Since(v.keysAt) < v.cfg.JWKSCacheTTL
	backoff := v.failedRecentlyLocked()
	v.mu.Unlock()
	if fresh {
		return nil
	}
	if backoff {
		return errFetchBackoff
	}
	return v.fetchKeys(ctx)
}

// failedRecentlyLocked reports whether the last fetch failed within the backoff. Needs mu.
func (v *OIDCValidator) failedRecentlyLocked() bool {
	backoff := min(v.cfg.JWKSCacheTTL/10, maxFetchBackoff)
	return !v.lastFetchFail.IsZero() && time.Since(v.lastFetchFail) < backoff
}

// fetchKeys downloads and stores keys. Needs fetchMu. The result is shared, so it
// must not depend on whether the caller that started it is still connected.
func (v *OIDCValidator) fetchKeys(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), fetchTimeout)
	defer cancel()
	keys, url, err := v.downloadKeys(ctx)
	v.mu.Lock()
	defer v.mu.Unlock()
	if err != nil {
		v.lastFetchFail = time.Now()
		return err
	}
	v.keys, v.keysAt, v.jwksURL = keys, time.Now(), url
	v.lastFetchFail = time.Time{}
	return nil
}
