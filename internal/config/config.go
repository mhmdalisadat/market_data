package config

import (
	"bufio"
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
	TSETMCBaseURL       string
	TSETMCTimeout       time.Duration
	TSETMCMaxRetries    int
	TSETMCRetryBackoff  time.Duration
	TSETMCMinInterval   time.Duration
	YahooBaseURL        string
	YahooTimeout        time.Duration
	YahooMaxRetries     int
	YahooRetryBackoff   time.Duration
	YahooMinInterval    time.Duration
	LogLevel            string
}

func Load() (Config, error) {
	loadDotEnv(".env")
	keys, err := loadAPIKeys()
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
		RequireAPIKey:       true,
		CacheTTL:            6 * time.Minute,
		CacheMaxStale:       time.Hour,
		RefreshInterval:     5 * time.Minute,
		RefreshTimeout:      3 * time.Minute,
		TGJUBaseURL:         env("TGJU_BASE_URL", "https://www.tgju.org"),
		TGJUTimeout:         20 * time.Second,
		TGJUMaxRetries:      envInt("TGJU_MAX_RETRIES", 3),
		TGJURetryBackoff:    envDuration("TGJU_RETRY_BACKOFF", 200*time.Millisecond),
		TGJUMinInterval:     250 * time.Millisecond,
		TSETMCBaseURL:       env("TSETMC_BASE_URL", "https://cdn.tsetmc.com"),
		TSETMCTimeout:       20 * time.Second,
		TSETMCMaxRetries:    envInt("TSETMC_MAX_RETRIES", 3),
		TSETMCRetryBackoff:  envDuration("TSETMC_RETRY_BACKOFF", 200*time.Millisecond),
		TSETMCMinInterval:   250 * time.Millisecond,
		YahooBaseURL:        env("YAHOO_BASE_URL", "https://query1.finance.yahoo.com"),
		YahooTimeout:        envDuration("YAHOO_TIMEOUT", 25*time.Second),
		YahooMaxRetries:     envInt("YAHOO_MAX_RETRIES", 2),
		YahooRetryBackoff:   envDuration("YAHOO_RETRY_BACKOFF", 200*time.Millisecond),
		YahooMinInterval:    250 * time.Millisecond,
		LogLevel:            "info",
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
	tsetmcURL, err := url.Parse(c.TSETMCBaseURL)
	if err != nil || tsetmcURL.Scheme == "" || tsetmcURL.Host == "" {
		return fmt.Errorf("TSETMC_BASE_URL must be an absolute URL")
	}
	if c.TSETMCTimeout <= 0 {
		return fmt.Errorf("TSETMC_TIMEOUT must be positive")
	}
	if c.TSETMCMaxRetries < 1 || c.TSETMCMaxRetries > 5 {
		return fmt.Errorf("TSETMC_MAX_RETRIES must be between 1 and 5")
	}
	if c.TSETMCRetryBackoff <= 0 {
		return fmt.Errorf("TSETMC_RETRY_BACKOFF must be positive")
	}
	if c.TSETMCMinInterval < 0 {
		return fmt.Errorf("TSETMC_MIN_INTERVAL cannot be negative")
	}
	yahooURL, err := url.Parse(c.YahooBaseURL)
	if err != nil || yahooURL.Scheme == "" || yahooURL.Host == "" {
		return fmt.Errorf("YAHOO_BASE_URL must be an absolute URL")
	}
	if c.YahooTimeout <= 0 {
		return fmt.Errorf("YAHOO_TIMEOUT must be positive")
	}
	if c.YahooMaxRetries < 1 || c.YahooMaxRetries > 5 {
		return fmt.Errorf("YAHOO_MAX_RETRIES must be between 1 and 5")
	}
	if c.YahooRetryBackoff <= 0 {
		return fmt.Errorf("YAHOO_RETRY_BACKOFF must be positive")
	}
	if c.YahooMinInterval < 0 {
		return fmt.Errorf("YAHOO_MIN_INTERVAL cannot be negative")
	}
	return nil
}

func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		if _, exists := os.LookupEnv(key); exists {
			continue
		}
		_ = os.Setenv(key, unquoteEnv(strings.TrimSpace(value)))
	}
}

func unquoteEnv(value string) string {
	if len(value) >= 2 {
		if (value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'') {
			return value[1 : len(value)-1]
		}
	}
	return value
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
