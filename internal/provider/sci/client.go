package sci

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/avent/market-data/internal/domain"
)

const (
	defaultBaseURL = "https://amar.org.ir"
	pricesPath     = "/prices"
	cacheTTL       = 24 * time.Hour
	maxBody        = 16 << 20
)

// Client downloads the official SCI national CPI workbook.
// amar.org.ir serves its certificate without the intermediate CA, so this
// client skips TLS verification for that host only. The payload is public statistics.
type Client struct {
	baseURL string
	http    *http.Client
	now     func() time.Time

	mu        sync.Mutex
	cached    domain.InflationSeries
	cachedAt  time.Time
	sourceURL string
}

func NewClient() *Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} //nolint:gosec // SCI omits the intermediate certificate
	return &Client{
		baseURL: defaultBaseURL,
		http: &http.Client{
			Timeout:   60 * time.Second,
			Transport: transport,
		},
		now: time.Now,
	}
}

func (c *Client) CPI(ctx context.Context) (domain.InflationSeries, error) {
	c.mu.Lock()
	if len(c.cached.Points) > 0 && c.now().Before(c.cachedAt.Add(cacheTTL)) {
		out := c.cached
		c.mu.Unlock()
		return out, nil
	}
	c.mu.Unlock()

	html, err := c.get(ctx, c.baseURL+pricesPath)
	if err != nil {
		return domain.InflationSeries{}, err
	}
	path := newestNationalWorkbook(string(html))
	if path == "" {
		return domain.InflationSeries{}, fmt.Errorf("%w: no ts_national workbook on SCI prices page", domain.ErrInflationUnavailable)
	}
	body, err := c.get(ctx, c.baseURL+path)
	if err != nil {
		return domain.InflationSeries{}, err
	}
	series, err := ParseNationalWorkbook(body)
	if err != nil {
		return domain.InflationSeries{}, fmt.Errorf("%w: %v", domain.ErrInflationUnavailable, err)
	}
	series.SourceURL = c.baseURL + path
	series.RetrievedAt = c.now().UTC().Format(time.RFC3339)

	c.mu.Lock()
	c.cached = series
	c.cachedAt = c.now()
	c.sourceURL = series.SourceURL
	c.mu.Unlock()
	return series, nil
}

func (c *Client) get(ctx context.Context, rawURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "avent-market-data/1.0")
	req.Header.Set("Accept", "*/*")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrInflationUnavailable, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: sci http %d", domain.ErrInflationUnavailable, resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return nil, fmt.Errorf("%w: read sci body", domain.ErrInflationUnavailable)
	}
	if strings.Contains(rawURL, ".xlsx") && (len(body) < 4 || string(body[:2]) != "PK") {
		return nil, fmt.Errorf("%w: sci workbook is not xlsx", domain.ErrInflationUnavailable)
	}
	return body, nil
}
