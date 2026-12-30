package auth_test

import (
	"testing"
	"time"
)

func TestWithdrawnKeyRejectedAfterIdle(t *testing.T) {
	oldKey, next := newKey(t), newKey(t)
	f := &fakeJWKS{key: oldKey, kid: "old"}
	v := validatorFor(t, f, 20*time.Millisecond)
	tok := signM2M(t, oldKey, "old")
	if _, err := v.ValidateM2M(t.Context(), tok); err != nil {
		t.Fatal(err)
	}
	f.set(func(f *fakeJWKS) { f.key, f.kid = next, "next" })
	time.Sleep(200 * time.Millisecond)
	if _, err := v.ValidateM2M(t.Context(), tok); err == nil {
		t.Fatal("withdrawn key accepted long after the cache expired")
	}
}

func TestStaleKeysSurviveLongOutageWithoutBlocking(t *testing.T) {
	key := newKey(t)
	f := &fakeJWKS{key: key, kid: "live"}
	v := validatorFor(t, f, 20*time.Millisecond)
	tok := signM2M(t, key, "live")
	if _, err := v.ValidateM2M(t.Context(), tok); err != nil {
		t.Fatal(err)
	}
	f.set(func(f *fakeJWKS) { f.down, f.delay = true, 200*time.Millisecond })
	time.Sleep(200 * time.Millisecond)
	// The first request after idling may wait for the failed refresh.
	if _, err := v.ValidateM2M(t.Context(), tok); err != nil {
		t.Fatalf("outage rejected a known key: %v", err)
	}
	for range 5 {
		time.Sleep(10 * time.Millisecond)
		start := time.Now()
		if _, err := v.ValidateM2M(t.Context(), tok); err != nil {
			t.Fatalf("outage rejected a known key: %v", err)
		}
		if d := time.Since(start); d > 100*time.Millisecond {
			t.Fatalf("request blocked %s on a JWKS outage", d)
		}
	}
}

func TestStaleKeysRefreshOnceInBackground(t *testing.T) {
	key := newKey(t)
	f := &fakeJWKS{key: key, kid: "live"}
	v := validatorFor(t, f, 300*time.Millisecond)
	tok := signM2M(t, key, "live")
	if _, err := v.ValidateM2M(t.Context(), tok); err != nil {
		t.Fatal(err)
	}
	time.Sleep(350 * time.Millisecond)
	f.set(func(f *fakeJWKS) { f.delay = 50 * time.Millisecond })
	for range 20 {
		if _, err := v.ValidateM2M(t.Context(), tok); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(120 * time.Millisecond)
	if n := f.hitCount(); n != 2 {
		t.Fatalf("jwks hits=%d want 2 (initial load and one background refresh)", n)
	}
}
