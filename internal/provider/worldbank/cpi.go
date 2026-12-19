package worldbank

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/avent/market-data/internal/domain"
)

const cpiURL = "https://api.worldbank.org/v2/country/IRN/indicator/FP.CPI.TOTL?format=json&per_page=80"

// Client reads the World Bank annual CPI index (2010 = 100) for Iran.
// This is a fallback when the monthly SCI workbook cannot be fetched.
type Client struct {
	http *http.Client
	now  func() time.Time
}

func NewClient() *Client {
	return &Client{
		http: &http.Client{Timeout: 25 * time.Second},
		now:  time.Now,
	}
}

type wbMeta struct {
	LastUpdated string `json:"lastupdated"`
}

type wbRow struct {
	Date  string   `json:"date"`
	Value *float64 `json:"value"`
}

func (c *Client) CPI(ctx context.Context) (domain.InflationSeries, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, cpiURL, nil)
	if err != nil {
		return domain.InflationSeries{}, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "avent-market-data/1.0")
	resp, err := c.http.Do(req)
	if err != nil {
		return domain.InflationSeries{}, fmt.Errorf("%w: %v", domain.ErrInflationUnavailable, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return domain.InflationSeries{}, fmt.Errorf("%w: world bank http %d", domain.ErrInflationUnavailable, resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return domain.InflationSeries{}, fmt.Errorf("%w: read world bank", domain.ErrInflationUnavailable)
	}
	var payload []json.RawMessage
	if err := json.Unmarshal(body, &payload); err != nil || len(payload) < 2 {
		return domain.InflationSeries{}, fmt.Errorf("%w: decode world bank", domain.ErrInflationUnavailable)
	}
	var rows []wbRow
	if err := json.Unmarshal(payload[1], &rows); err != nil {
		return domain.InflationSeries{}, fmt.Errorf("%w: decode world bank rows", domain.ErrInflationUnavailable)
	}
	points := make([]domain.InflationPoint, 0, len(rows))
	for i := len(rows) - 1; i >= 0; i-- {
		row := rows[i]
		if row.Value == nil || *row.Value <= 0 {
			continue
		}
		year, err := strconv.Atoi(row.Date)
		if err != nil {
			continue
		}
		points = append(points, domain.InflationPoint{
			Date:  fmt.Sprintf("%04d-01-01", year),
			Year:  year,
			Index: *row.Value,
		})
	}
	if len(points) == 0 {
		return domain.InflationSeries{}, fmt.Errorf("%w: empty world bank CPI", domain.ErrInflationUnavailable)
	}
	return domain.InflationSeries{
		ID:          "cpi_ir_wb_annual",
		Name:        "Consumer price index (2010 = 100)",
		Region:      "IR",
		Source:      "World Bank",
		SourceURL:   cpiURL,
		Frequency:   "annual",
		BaseYear:    2010,
		Unit:        "index",
		RetrievedAt: c.now().UTC().Format(time.RFC3339),
		LastDate:    points[len(points)-1].Date,
		Points:      points,
	}, nil
}
