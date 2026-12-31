package config_test

import (
	"testing"

	"github.com/shrimlum/panchang/internal/config"
)

func TestLoadAuthDisabledDefaults(t *testing.T) {
	t.Setenv("AUTH_DISABLED", "true")
	t.Setenv("ALLOW_INSECURE_AUTH_DISABLED", "true")
	// Clear auth-related envs that might leak from the environment.
	for _, k := range []string{
		"OIDC_ISSUER", "API_AUDIENCE", "API_ALLOWED_CLIENTS", "REQUIRE_SWISS", "SE_EPHE_PATH",
	} {
		t.Setenv(k, "")
	}
	c, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !c.AuthDisabled {
		t.Fatal("expected AUTH_DISABLED")
	}
	if c.HTTPAddr != ":8080" {
		t.Fatalf("addr %q", c.HTTPAddr)
	}
	if c.MaxRangeDays != 366 {
		t.Fatalf("max range %d", c.MaxRangeDays)
	}
	if c.MaxBodyBytes != 65536 {
		t.Fatalf("body %d", c.MaxBodyBytes)
	}
}

func TestLoadAuthRequiresFields(t *testing.T) {
	t.Setenv("AUTH_DISABLED", "false")
	t.Setenv("ALLOW_INSECURE_AUTH_DISABLED", "")
	t.Setenv("OIDC_ISSUER", "")
	t.Setenv("API_AUDIENCE", "")
	t.Setenv("API_ALLOWED_CLIENTS", "")
	if _, err := config.Load(); err == nil {
		t.Fatal("expected error")
	}
	t.Setenv("OIDC_ISSUER", "https://idp.example")
	t.Setenv("API_AUDIENCE", "panchang-api")
	t.Setenv("API_ALLOWED_CLIENTS", "test-client")
	c, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(c.APIAllowedClients) != 1 || c.APIAllowedClients[0] != "test-client" {
		t.Fatalf("%v", c.APIAllowedClients)
	}
}

func TestLoadRequireSwissNeedsPath(t *testing.T) {
	t.Setenv("AUTH_DISABLED", "true")
	t.Setenv("ALLOW_INSECURE_AUTH_DISABLED", "true")
	t.Setenv("REQUIRE_SWISS", "true")
	t.Setenv("SE_EPHE_PATH", "")
	if _, err := config.Load(); err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadBadNumber(t *testing.T) {
	t.Setenv("AUTH_DISABLED", "true")
	t.Setenv("ALLOW_INSECURE_AUTH_DISABLED", "true")
	t.Setenv("HTTP_MAX_INFLIGHT", "nope")
	if _, err := config.Load(); err == nil {
		t.Fatal("expected error")
	}
}
