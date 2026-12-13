package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	HTTPAddr            string
	ReadTimeout         time.Duration
	WriteTimeout        time.Duration
	IdleTimeout         time.Duration
	ShutdownTimeout     time.Duration
	MaxRequestBodyBytes int64
	RateLimitRPS        float64
	RateLimitBurst      int
	APIKeys             []string
	RequireAPIKey       bool
	CacheTTL            time.Duration
	CacheMaxStale       time.Duration
	RefreshInterval     time.Duration
	RefreshTimeout      time.Duration
	TGJUBaseURL         string
	TGJUTimeout         time.Duration
	TGJUMaxRetries      int
	TGJURetryBackoff    time.Duration
	TGJUMinInterval     time.Duration
	LogLevel            string
}

func Load() (Config, error) {
	keys, err := loadAPIKeys()
	if err != nil {
		return Config{}, err
	}
	requireKey, err := envBool("REQUIRE_API_KEY", false)
	if err != nil {
		return Config{}, err
	}
	cfg := Config{
		HTTPAddr:            env("HTTP_ADDR", ":8080"),
		ReadTimeout:         envDuration("HTTP_READ_TIMEOUT", 10*time.Second),
		WriteTimeout:        envDuration("HTTP_WRITE_TIMEOUT", 60*time.Second),
		IdleTimeout:         envDuration("HTTP_IDLE_TIMEOUT", 60*time.Second),
		ShutdownTimeout:     envDuration("HTTP_SHUTDOWN_TIMEOUT", 10*time.Second),
		MaxRequestBodyBytes: envInt64("HTTP_MAX_BODY_BYTES", 1<<20),
		RateLimitRPS:        envFloat("RATE_LIMIT_RPS", 20),
		RateLimitBurst:      envInt("RATE_LIMIT_BURST", 40),
		APIKeys:             keys,
		RequireAPIKey:       requireKey,
		CacheTTL:            envDuration("CACHE_TTL", 6*time.Minute),
		CacheMaxStale:       envDuration("CACHE_MAX_STALE", time.Hour),
		RefreshInterval:     envDuration("REFRESH_INTERVAL", 5*time.Minute),
		RefreshTimeout:      envDuration("REFRESH_TIMEOUT", 3*time.Minute),
		TGJUBaseURL:         env("TGJU_BASE_URL", "https://www.tgju.org"),
		TGJUTimeout:         envDuration("TGJU_TIMEOUT", 15*time.Second),
		TGJUMaxRetries:      envInt("TGJU_MAX_RETRIES", 3),
		TGJURetryBackoff:    envDuration("TGJU_RETRY_BACKOFF", 200*time.Millisecond),
		TGJUMinInterval:     envDuration("TGJU_MIN_INTERVAL", 250*time.Millisecond),
		LogLevel:            env("LOG_LEVEL", "info"),
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	if c.HTTPAddr == "" {
		return fmt.Errorf("HTTP_ADDR is required")
	}
	if c.ReadTimeout <= 0 || c.WriteTimeout <= 0 || c.IdleTimeout <= 0 || c.ShutdownTimeout <= 0 {
		return fmt.Errorf("HTTP timeouts must be positive")
	}
	if c.MaxRequestBodyBytes <= 0 {
		return fmt.Errorf("HTTP_MAX_BODY_BYTES must be positive")
	}
	if c.RateLimitRPS <= 0 || c.RateLimitBurst <= 0 {
		return fmt.Errorf("rate limit values must be positive")
	}
	if c.CacheTTL <= 0 {
		return fmt.Errorf("CACHE_TTL must be positive")
	}
	if c.CacheMaxStale < c.CacheTTL {
		return fmt.Errorf("CACHE_MAX_STALE must be greater than or equal to CACHE_TTL")
	}
	if c.RefreshInterval <= 0 {
		return fmt.Errorf("REFRESH_INTERVAL must be positive")
	}
	if c.RefreshTimeout <= 0 {
		return fmt.Errorf("REFRESH_TIMEOUT must be positive")
	}
	if c.RequireAPIKey && len(c.APIKeys) == 0 {
		return fmt.Errorf("API_KEYS or API_KEY_FILE is required")
	}
	u, err := url.Parse(c.TGJUBaseURL)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return fmt.Errorf("TGJU_BASE_URL must be an absolute URL")
	}
	if c.TGJUTimeout <= 0 {
		return fmt.Errorf("TGJU_TIMEOUT must be positive")
	}
	if c.TGJUMaxRetries < 1 || c.TGJUMaxRetries > 5 {
		return fmt.Errorf("TGJU_MAX_RETRIES must be between 1 and 5")
	}
	if c.TGJURetryBackoff <= 0 {
		return fmt.Errorf("TGJU_RETRY_BACKOFF must be positive")
	}
	if c.TGJUMinInterval < 0 {
		return fmt.Errorf("TGJU_MIN_INTERVAL cannot be negative")
	}
	return nil
}

func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envDuration(key string, fallback time.Duration) time.Duration {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return fallback
	}
	return d
}

func envInt(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func envInt64(key string, fallback int64) int64 {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return fallback
	}
	return n
}

func envFloat(key string, fallback float64) float64 {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return fallback
	}
	return n
}

func loadAPIKeys() ([]string, error) {
	keys := splitCSV(os.Getenv("API_KEYS"))
	path := strings.TrimSpace(os.Getenv("API_KEY_FILE"))
	if path == "" {
		return dedupe(keys), nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read API_KEY_FILE: %w", err)
	}
	text := strings.ReplaceAll(string(b), "\r\n", "\n")
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		keys = append(keys, splitCSV(line)...)
	}
	return dedupe(keys), nil
}

func dedupe(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, key := range in {
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, key)
	}
	return out
}

func envBool(key string, fallback bool) (bool, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback, nil
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return false, fmt.Errorf("%s must be true or false", key)
	}
	return b, nil
}

func splitCSV(v string) []string {
	if strings.TrimSpace(v) == "" {
		return nil
	}
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
