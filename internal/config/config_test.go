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

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.RequireAPIKey {
		t.Fatal("expected required API key")
	}
	if cfg.HTTPAddr != ":8080" || cfg.RefreshInterval != 5*time.Minute || cfg.TGJUTimeout != 20*time.Second {
		t.Fatalf("unexpected hardcoded settings: %+v", cfg)
	}
	got := stringsJoin(cfg.APIKeys)
	if got != "gamma,delta,alpha,beta" {
		t.Fatalf("keys %s", got)
	}
}

func TestRequireAPIKeyWithoutKeys(t *testing.T) {
	t.Setenv("API_KEYS", "")
	t.Setenv("API_KEY_FILE", "")
	if _, err := Load(); err == nil {
		t.Fatal("expected missing API key")
	}
}

func TestLoadIgnoresRuntimeOverrides(t *testing.T) {
	t.Setenv("API_KEYS", "secret")
	t.Setenv("HTTP_ADDR", ":9090")
	t.Setenv("REQUIRE_API_KEY", "false")
	t.Setenv("REFRESH_INTERVAL", "1s")
	t.Setenv("REFRESH_TIMEOUT", "1s")
	t.Setenv("CACHE_TTL", "1s")
	t.Setenv("CACHE_MAX_STALE", "1s")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("TGJU_TIMEOUT", "1s")
	t.Setenv("TGJU_MIN_INTERVAL", "1s")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPAddr != ":8080" || !cfg.RequireAPIKey || cfg.LogLevel != "info" {
		t.Fatalf("runtime overrides were applied: %+v", cfg)
	}
	if cfg.RefreshInterval != 5*time.Minute || cfg.RefreshTimeout != 3*time.Minute {
		t.Fatalf("refresh settings changed: %+v", cfg)
	}
	if cfg.CacheTTL != 6*time.Minute || cfg.CacheMaxStale != time.Hour {
		t.Fatalf("cache settings changed: %+v", cfg)
	}
	if cfg.TGJUTimeout != 20*time.Second || cfg.TGJUMinInterval != 250*time.Millisecond {
		t.Fatalf("tgju settings changed: %+v", cfg)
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
