package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/shrimlum/panchang/internal/config"
)

func TestLoadDotEnv(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	content := "DOTENV_TEST_A=one\n# comment\nexport DOTENV_TEST_B=\"two\"\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DOTENV_TEST_A", "keep")
	if err := config.LoadDotEnv(path); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("DOTENV_TEST_A") != "keep" {
		t.Fatalf("existing env overwritten: %q", os.Getenv("DOTENV_TEST_A"))
	}
	if os.Getenv("DOTENV_TEST_B") != "two" {
		t.Fatalf("DOTENV_TEST_B=%q", os.Getenv("DOTENV_TEST_B"))
	}
	if err := config.LoadDotEnv(filepath.Join(dir, "missing.env")); err != nil {
		t.Fatal(err)
	}
}
