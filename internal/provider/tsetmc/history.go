package tsetmc

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/avent/market-data/internal/domain"
)

type dailyHistoryResponse struct {
	ClosingPriceDaily []dailyRow `json:"closingPriceDaily"`
}

type dailyRow struct {
	DEven      int     `json:"dEven"`
	Open       float64 `json:"priceFirst"`
	High       float64 `json:"priceMax"`
	Low        float64 `json:"priceMin"`
	Close      float64 `json:"pClosing"`
	Last       float64 `json:"pDrCotVal"`
	Volume     float64 `json:"qTotTran5J"`
	TradeCount float64 `json:"zTotTran"`
}

func ParseInsCodes(body []byte) (map[string]string, error) {
	var payload marketWatchResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("parse market watch: %w", err)
	}
	out := make(map[string]string, len(payload.MarketWatch))
	for _, row := range payload.MarketWatch {
		ticker := NormalizeTicker(row.Ticker)
		if ticker == "" || row.InsCode == "" {
			continue
		}
		out[ticker] = row.InsCode
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no instrument codes in market watch")
	}
	return out, nil
}

func ParseDailyHistory(body []byte) ([]domain.Bar, error) {
	var payload dailyHistoryResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("parse daily history: %w", err)
	}
	if len(payload.ClosingPriceDaily) == 0 {
		return nil, fmt.Errorf("empty daily history")
	}
	out := make([]domain.Bar, 0, len(payload.ClosingPriceDaily))
	seen := map[string]struct{}{}
	for _, row := range payload.ClosingPriceDaily {
		if row.TradeCount == 0 && row.Volume == 0 {
			continue
		}
		day, err := parseDEven(row.DEven)
		if err != nil {
			continue
		}
		closePx, ok := positiveInt(row.Close)
		if !ok {
			closePx, ok = positiveInt(row.Last)
		}
		if !ok {
			continue
		}
		open, _ := positiveInt(row.Open)
		high, _ := positiveInt(row.High)
		low, _ := positiveInt(row.Low)
		if open == 0 {
			open = closePx
		}
		if high == 0 {
			high = closePx
		}
		if low == 0 {
			low = closePx
		}
		key := day.Format("2006-01-02")
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		vol, _ := positiveInt(row.Volume)
		out = append(out, domain.Bar{
			Date:   day,
			Open:   open,
			High:   high,
			Low:    low,
			Close:  closePx,
			Scale:  0,
			Volume: vol,
		})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no usable daily history rows")
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Date.Before(out[j].Date) })
	return out, nil
}

func parseDEven(v int) (time.Time, error) {
	if v < 19000101 {
		return time.Time{}, fmt.Errorf("invalid dEven")
	}
	return time.Parse("20060102", fmt.Sprintf("%08d", v))
}
