package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestValidateRejectsBadTGJUURL(t *testing.T) {
	cfg := Config{
		HTTPAddr:            ":8080",
		ReadTimeout:         time.Second,
		WriteTimeout:        time.Second,
		IdleTimeout:         time.Second,
		ShutdownTimeout:     time.Second,
		MaxRequestBodyBytes: 1024,
		RateLimitRPS:        1,
		RateLimitBurst:      1,
		CacheTTL:            time.Second,
		CacheMaxStale:       time.Minute,
		RefreshInterval:     5 * time.Minute,
		RefreshTimeout:      time.Minute,
		TGJUBaseURL:         "not-a-url",
		TGJUTimeout:         time.Second,
		TGJUMaxRetries:      2,
		TGJURetryBackoff:    time.Millisecond,
	}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected invalid base URL")
	}
}

func TestLoadAPIKeyFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "api_key.txt")
	if err := os.WriteFile(path, []byte("# comment\nalpha\nbeta,gamma\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("API_KEY_FILE", path)
	t.Setenv("API_KEYS", "gamma,delta")
	t.Setenv("REQUIRE_API_KEY", "true")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.RequireAPIKey {
		t.Fatal("expected required API key")
	}
	got := stringsJoin(cfg.APIKeys)
	if got != "gamma,delta,alpha,beta" {
		t.Fatalf("keys %s", got)
	}
}

func TestRequireAPIKeyWithoutKeys(t *testing.T) {
	t.Setenv("REQUIRE_API_KEY", "true")
	t.Setenv("API_KEYS", "")
	t.Setenv("API_KEY_FILE", "")
	if _, err := Load(); err == nil {
		t.Fatal("expected missing API key")
	}
}

func stringsJoin(parts []string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += ","
		}
		out += p
	}
	return out
}
