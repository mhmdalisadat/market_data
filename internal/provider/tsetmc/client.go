package tsetmc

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

const (
	marketWatchPath      = "/api/ClosingPrice/GetMarketWatch"
	closingPriceInfoPath = "/api/ClosingPrice/GetClosingPriceInfo/"
	dailyHistoryPath     = "/api/ClosingPrice/GetClosingPriceDailyList/"
	instrumentSearchPath = "/api/Instrument/GetInstrumentSearch/"
	historyFallbackDepth = 400 // trading days; enough for 6m/1y when full /0 fails
)

var insCodePattern = regexp.MustCompile(`^[0-9]{1,20}$`)

type Client struct {
	baseURL     *url.URL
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
	BaseURL     string
	Timeout     time.Duration
	MaxRetries  int
	Backoff     time.Duration
	MinInterval time.Duration
	HTTPClient  *http.Client
}

func NewClient(cfg ClientConfig) (*Client, error) {
	base, err := url.Parse(cfg.BaseURL)
	if err != nil || base.Scheme == "" || base.Host == "" {
		return nil, fmt.Errorf("invalid TSETMC base URL")
	}
	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{
			Timeout: cfg.Timeout,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 5 {
					return fmt.Errorf("too many redirects")
				}
				if req.URL.Host != base.Host {
					return fmt.Errorf("redirect outside TSETMC host")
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
		httpClient:  httpClient,
		maxBody:     8 << 20,
		maxRetries:  retries,
		backoff:     cfg.Backoff,
		minInterval: cfg.MinInterval,
		userAgent:   "Mozilla/5.0 (compatible; MarketDataProvider/1.0)",
	}, nil
}

func (c *Client) MarketWatchURL() string {
	u := *c.baseURL
	u.Path = strings.TrimRight(c.baseURL.Path, "/") + marketWatchPath
	q := url.Values{}
	q.Set("market", "0")
	for i := 1; i <= 9; i++ {
		q.Add(fmt.Sprintf("paperTypes[%d]", i-1), fmt.Sprintf("%d", i))
	}
	q.Set("withBestLimits", "false")
	q.Set("hEven", "0")
	q.Set("RefID", "0")
	u.RawQuery = q.Encode()
	u.Fragment = ""
	return u.String()
}

func (c *Client) GetClosingPriceInfo(ctx context.Context, insCode string) ([]byte, error) {
	if !insCodePattern.MatchString(insCode) {
		return nil, fmt.Errorf("invalid instrument code")
	}
	u := *c.baseURL
	u.Path = strings.TrimRight(c.baseURL.Path, "/") + closingPriceInfoPath + insCode
	u.RawQuery = ""
	u.Fragment = ""
	return c.getWithRetry(ctx, u.String())
}

func (c *Client) DailyHistoryURL(insCode string, depth int) (string, error) {
	if !insCodePattern.MatchString(insCode) {
		return "", fmt.Errorf("invalid instrument code")
	}
	if depth < 0 {
		return "", fmt.Errorf("invalid history depth")
	}
	u := *c.baseURL
	u.Path = strings.TrimRight(c.baseURL.Path, "/") + dailyHistoryPath + insCode + "/" + fmt.Sprintf("%d", depth)
	u.RawQuery = ""
	u.Fragment = ""
	return u.String(), nil
}

func (c *Client) InstrumentSearchURL(ticker string) (string, error) {
	ticker = strings.TrimSpace(ticker)
	if ticker == "" {
		return "", fmt.Errorf("empty ticker")
	}
	u := *c.baseURL
	// Put the raw ticker in Path; url.URL.String escapes once. Pre-escaping
	// with PathEscape would double-encode (%) and TSETMC returns empty hits.
	u.Path = strings.TrimRight(c.baseURL.Path, "/") + instrumentSearchPath + ticker
	u.RawPath = ""
	u.RawQuery = ""
	u.Fragment = ""
	return u.String(), nil
}

func (c *Client) GetDailyHistory(ctx context.Context, insCode string) ([]byte, error) {
	pageURL, err := c.DailyHistoryURL(insCode, 0)
	if err != nil {
		return nil, err
	}
	body, err := c.getWithRetry(ctx, pageURL)
	if err == nil {
		return body, nil
	}
	// Full dumps intermittently 500 on TSETMC; limited depth usually still works.
	fallbackURL, fallbackErr := c.DailyHistoryURL(insCode, historyFallbackDepth)
	if fallbackErr != nil {
		return nil, err
	}
	fallbackBody, fallbackFetchErr := c.getWithRetry(ctx, fallbackURL)
	if fallbackFetchErr != nil {
		return nil, err
	}
	return fallbackBody, nil
}

func (c *Client) GetInstrumentSearch(ctx context.Context, ticker string) ([]byte, error) {
	pageURL, err := c.InstrumentSearchURL(ticker)
	if err != nil {
		return nil, err
	}
	return c.getWithRetry(ctx, pageURL)
}

func (c *Client) GetMarketWatch(ctx context.Context) ([]byte, error) {
	pageURL := c.MarketWatchURL()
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
	req.Header.Set("Accept", "application/json, text/plain, */*")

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
	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("upstream status %d", resp.StatusCode)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, false, fmt.Errorf("upstream status %d", resp.StatusCode)
	}
	return body, false, nil
}
