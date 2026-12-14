package tgju

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

var profileIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

type Client struct {
	baseURL     *url.URL
	historyBase *url.URL
	httpClient  *http.Client
	maxBody     int64
	maxRetries  int
	backoff     time.Duration
	minInterval time.Duration
	userAgent   string
	mu          sync.Mutex
	lastRequest time.Time
}

type ClientConfig struct {
	BaseURL        string
	HistoryBaseURL string
	Timeout        time.Duration
	MaxRetries     int
	Backoff        time.Duration
	MinInterval    time.Duration
	HTTPClient     *http.Client
}

func NewClient(cfg ClientConfig) (*Client, error) {
	base, err := url.Parse(cfg.BaseURL)
	if err != nil || base.Scheme == "" || base.Host == "" {
		return nil, fmt.Errorf("invalid TGJU base URL")
	}
	historyRaw := strings.TrimSpace(cfg.HistoryBaseURL)
	if historyRaw == "" {
		historyRaw = "https://api.tgju.org"
	}
	historyBase, err := url.Parse(historyRaw)
	if err != nil || historyBase.Scheme == "" || historyBase.Host == "" {
		return nil, fmt.Errorf("invalid TGJU history base URL")
	}
	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{
			Timeout: cfg.Timeout,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 5 {
					return fmt.Errorf("too many redirects")
				}
				host := req.URL.Host
				if host != base.Host && host != historyBase.Host {
					return fmt.Errorf("redirect outside TGJU host")
				}
				return nil
			},
		}
	}
	retries := cfg.MaxRetries
	if retries < 1 {
		retries = 1
	}
	return &Client{
		baseURL:     base,
		historyBase: historyBase,
		httpClient:  httpClient,
		maxBody:     8 << 20,
		maxRetries:  retries,
		backoff:     cfg.Backoff,
		minInterval: cfg.MinInterval,
		userAgent:   "MarketDataProvider/1.0",
	}, nil
}

func (c *Client) ProfileURL(profileID string) (string, error) {
	if !profileIDPattern.MatchString(profileID) {
		return "", fmt.Errorf("invalid profile identifier")
	}
	u := *c.baseURL
	u.Path = strings.TrimRight(c.baseURL.Path, "/") + "/profile/" + profileID
	u.RawQuery = ""
	u.Fragment = ""
	return u.String(), nil
}

func (c *Client) HistoryURL(profileID string) (string, error) {
	if !profileIDPattern.MatchString(profileID) {
		return "", fmt.Errorf("invalid profile identifier")
	}
	u := *c.historyBase
	u.Path = strings.TrimRight(c.historyBase.Path, "/") + "/v1/market/indicator/summary-table-data/" + profileID
	u.RawQuery = ""
	u.Fragment = ""
	return u.String(), nil
}

func (c *Client) GetHistory(ctx context.Context, profileID string) ([]byte, error) {
	pageURL, err := c.HistoryURL(profileID)
	if err != nil {
		return nil, err
	}
	return c.getWithRetry(ctx, pageURL)
}

func (c *Client) GetProfile(ctx context.Context, profileID string) ([]byte, error) {
	pageURL, err := c.ProfileURL(profileID)
	if err != nil {
		return nil, err
	}
	return c.getWithRetry(ctx, pageURL)
}

func (c *Client) getWithRetry(ctx context.Context, pageURL string) ([]byte, error) {

	var lastErr error
	backoff := c.backoff
	if backoff <= 0 {
		backoff = 200 * time.Millisecond
	}
	for attempt := 1; attempt <= c.maxRetries; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if err := c.waitTurn(ctx); err != nil {
			return nil, err
		}
		body, retry, err := c.doGet(ctx, pageURL)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry || attempt == c.maxRetries {
			break
		}
		timer := time.NewTimer(backoff)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}
		backoff *= 2
	}
	return nil, lastErr
}

func (c *Client) waitTurn(ctx context.Context) error {
	if c.minInterval <= 0 {
		return nil
	}
	c.mu.Lock()
	wait := time.Duration(0)
	if !c.lastRequest.IsZero() {
		wait = time.Until(c.lastRequest.Add(c.minInterval))
	}
	if wait <= 0 {
		c.lastRequest = time.Now()
		c.mu.Unlock()
		return nil
	}
	c.lastRequest = time.Now().Add(wait)
	c.mu.Unlock()

	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (c *Client) doGet(ctx context.Context, pageURL string) ([]byte, bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer resp.Body.Close()

	limited := io.LimitReader(resp.Body, c.maxBody+1)
	body, err := io.ReadAll(limited)
	if err != nil {
		return nil, true, err
	}
	if int64(len(body)) > c.maxBody {
		return nil, false, fmt.Errorf("response too large")
	}
	if resp.StatusCode == http.StatusNotFound {
		return nil, false, fmt.Errorf("profile not found")
	}
	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("upstream status %d", resp.StatusCode)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, false, fmt.Errorf("upstream status %d", resp.StatusCode)
	}
	return body, false, nil
}
