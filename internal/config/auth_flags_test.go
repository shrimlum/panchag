package config_test

import (
	"strings"
	"testing"

	"github.com/shrimlum/panchang/internal/config"
)

func TestLoadAuthDisabledRequiresAllowInsecure(t *testing.T) {
	clearAuthEnvs(t)
	t.Setenv("AUTH_DISABLED", "true")
	t.Setenv("ALLOW_INSECURE_AUTH_DISABLED", "")
	if _, err := config.Load(); err == nil {
		t.Fatal("expected error when AUTH_DISABLED without allow flag")
	} else if !strings.Contains(err.Error(), "ALLOW_INSECURE_AUTH_DISABLED") {
		t.Fatalf("err=%v", err)
	}

	t.Setenv("ALLOW_INSECURE_AUTH_DISABLED", "true")
	c, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !c.AuthDisabled || !c.AllowInsecureAuthDisabled {
		t.Fatalf("%+v", c)
	}
}

func TestLoadAuthRejectsHTTPIssuer(t *testing.T) {
	clearAuthEnvs(t)
	t.Setenv("AUTH_DISABLED", "false")
	t.Setenv("OIDC_ISSUER", "http://idp.example")
	t.Setenv("API_AUDIENCE", "panchang-api")
	t.Setenv("API_ALLOWED_CLIENTS", "test-client")
	t.Setenv("ALLOW_INSECURE_OIDC_HTTP", "")
	if _, err := config.Load(); err == nil {
		t.Fatal("expected error for http issuer")
	}

	t.Setenv("ALLOW_INSECURE_OIDC_HTTP", "true")
	if _, err := config.Load(); err != nil {
		t.Fatal(err)
	}
}

func TestLoadElectionalRulesDefaults(t *testing.T) {
	clearAuthEnvs(t)
	t.Setenv("AUTH_DISABLED", "true")
	t.Setenv("ALLOW_INSECURE_AUTH_DISABLED", "true")
	t.Setenv("ELECTIONAL_RULES", "")
	t.Setenv("ELECTIONAL_RULES_DIR", "")
	c, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.ElectionalRulesDir != "data/electional" {
		t.Fatalf("dir=%q", c.ElectionalRulesDir)
	}
	t.Setenv("ELECTIONAL_RULES", "/tmp/purposes.tsv")
	t.Setenv("ELECTIONAL_RULES_DIR", "custom")
	c, err = config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.ElectionalRules != "/tmp/purposes.tsv" || c.ElectionalRulesDir != "custom" {
		t.Fatalf("%+v", c)
	}
}

func clearAuthEnvs(t *testing.T) {
	t.Helper()
	for _, k := range []string{
		"OIDC_ISSUER", "OIDC_JWKS_URL", "OIDC_DISCOVERY_URL", "API_AUDIENCE", "API_ALLOWED_CLIENTS",
		"REQUIRE_SWISS", "SE_EPHE_PATH", "ALLOW_INSECURE_AUTH_DISABLED", "ALLOW_INSECURE_OIDC_HTTP",
		"HTTP_MAX_INFLIGHT",
	} {
		t.Setenv(k, "")
	}
}
