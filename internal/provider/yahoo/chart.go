package yahoo

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/avent/market-data/internal/domain"
)

const priceScale = 2

type chartResponse struct {
	Chart chartPayload `json:"chart"`
}

type chartPayload struct {
	Result []chartResult `json:"result"`
	Error  *chartError   `json:"error"`
}

type chartError struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

type chartResult struct {
	Meta       chartMeta       `json:"meta"`
	Timestamp  []int64         `json:"timestamp"`
	Indicators chartIndicators `json:"indicators"`
}

type chartMeta struct {
	Currency           string  `json:"currency"`
	Symbol             string  `json:"symbol"`
	ExchangeTimezone   string  `json:"exchangeTimezoneName"`
	RegularMarketPrice float64 `json:"regularMarketPrice"`
	RegularMarketTime  int64   `json:"regularMarketTime"`
}

type chartIndicators struct {
	Quote    []chartQuote    `json:"quote"`
	AdjClose []chartAdjClose `json:"adjclose"`
}

type chartQuote struct {
	Open   []*float64 `json:"open"`
	High   []*float64 `json:"high"`
	Low    []*float64 `json:"low"`
	Close  []*float64 `json:"close"`
	Volume []*float64 `json:"volume"`
}

type chartAdjClose struct {
	AdjClose []*float64 `json:"adjclose"`
}

type Quote struct {
	Value           int64
	Scale           int
	Currency        string
	SourceUpdatedAt time.Time
}

func ParseQuote(body []byte) (Quote, error) {
	result, err := parseResult(body)
	if err != nil {
		return Quote{}, err
	}
	price := result.Meta.RegularMarketPrice
	if price <= 0 {
		// A live quote is unadjusted. Do not fall back to adjusted close,
		// otherwise a split/dividend can make the live quote inconsistent with
		// the quote endpoint's regularMarketPrice.
		if last := lastRawPositive(result); last > 0 {
			price = last
		}
	}
	value, err := floatToScaled(price, priceScale)
	if err != nil {
		return Quote{}, err
	}
	currency := result.Meta.Currency
	if currency == "" {
		currency = "USD"
	}
	updated := time.Time{}
	if result.Meta.RegularMarketTime > 0 {
		updated = time.Unix(result.Meta.RegularMarketTime, 0).UTC()
	}
	return Quote{
		Value:           value,
		Scale:           priceScale,
		Currency:        currency,
		SourceUpdatedAt: updated,
	}, nil
}

func ParseHistory(body []byte) ([]domain.Bar, error) {
	result, err := parseResult(body)
	if err != nil {
		return nil, err
	}
	if len(result.Timestamp) == 0 || len(result.Indicators.Quote) == 0 {
		return nil, fmt.Errorf("empty yahoo chart series")
	}
	quote := result.Indicators.Quote[0]
	var adj []*float64
	if len(result.Indicators.AdjClose) > 0 {
		adj = result.Indicators.AdjClose[0].AdjClose
	}

	out := make([]domain.Bar, 0, len(result.Timestamp))
	seen := map[string]struct{}{}
	location := time.UTC
	if name := strings.TrimSpace(result.Meta.ExchangeTimezone); name != "" {
		if loaded, err := time.LoadLocation(name); err == nil {
			location = loaded
		}
	}
	for i, ts := range result.Timestamp {
		rawClose := pickFloat(quote.Close, i)
		adjustedClose := pickFloat(adj, i)
		closePx := adjustedClose
		if closePx <= 0 {
			closePx = rawClose
		}
		if closePx <= 0 || rawClose <= 0 {
			continue
		}
		// Yahoo returns raw OHLC plus a separate adjusted close. Since this
		// service publishes adjusted stock history, scale all OHLC fields by
		// the same factor so candles and returns remain internally consistent.
		adjustment := 1.0
		if adjustedClose > 0 && rawClose > 0 {
			adjustment = adjustedClose / rawClose
		}
		open := pickFloat(quote.Open, i) * adjustment
		high := pickFloat(quote.High, i) * adjustment
		low := pickFloat(quote.Low, i) * adjustment
		if open <= 0 {
			open = closePx
		}
		if high <= 0 {
			high = closePx
		}
		if low <= 0 {
			low = closePx
		}
		local := time.Unix(ts, 0).In(location)
		day := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
		key := day.Format("2006-01-02")
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}

		closeScaled, err := floatToScaled(closePx, priceScale)
		if err != nil {
			continue
		}
		openScaled, _ := floatToScaled(open, priceScale)
		highScaled, _ := floatToScaled(high, priceScale)
		lowScaled, _ := floatToScaled(low, priceScale)
		if openScaled <= 0 {
			openScaled = closeScaled
		}
		if highScaled <= 0 {
			highScaled = closeScaled
		}
		if lowScaled <= 0 {
			lowScaled = closeScaled
		}
		rawCloseScaled, _ := floatToScaled(rawClose, priceScale)
		vol := int64(0)
		if v := pickFloat(quote.Volume, i); v > 0 && !math.IsNaN(v) && !math.IsInf(v, 0) {
			vol = int64(math.Round(v))
		}
		out = append(out, domain.Bar{
			Date:     day,
			Open:     openScaled,
			High:     highScaled,
			Low:      lowScaled,
			Close:    closeScaled,
			CloseRaw: rawCloseScaled,
			Scale:    priceScale,
			Volume:   vol,
		})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no usable yahoo history rows")
	}
	return out, nil
}

func parseResult(body []byte) (chartResult, error) {
	var payload chartResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		return chartResult{}, fmt.Errorf("parse yahoo chart: %w", err)
	}
	if payload.Chart.Error != nil {
		return chartResult{}, fmt.Errorf("yahoo chart error: %s", payload.Chart.Error.Description)
	}
	if len(payload.Chart.Result) == 0 {
		return chartResult{}, fmt.Errorf("empty yahoo chart result")
	}
	return payload.Chart.Result[0], nil
}

func lastRawPositive(result chartResult) float64 {
	if len(result.Indicators.Quote) == 0 {
		return 0
	}
	closes := result.Indicators.Quote[0].Close
	for i := len(closes) - 1; i >= 0; i-- {
		if v := pickFloat(closes, i); v > 0 {
			return v
		}
	}
	return 0
}

func pickFloat(values []*float64, i int) float64 {
	if i < 0 || i >= len(values) || values[i] == nil {
		return 0
	}
	v := *values[i]
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return v
}

func floatToScaled(v float64, scale int) (int64, error) {
	if v <= 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("non-positive price")
	}
	if scale < 0 || scale > 12 {
		return 0, fmt.Errorf("invalid scale")
	}
	factor := math.Pow10(scale)
	rounded := math.Round(v * factor)
	if rounded <= 0 || rounded > math.MaxInt64 {
		return 0, fmt.Errorf("price overflow")
	}
	return int64(rounded), nil
}
