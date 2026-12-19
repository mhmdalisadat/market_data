package tsetmc

import (
	"encoding/json"
	"fmt"
	"math"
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
	Yesterday  float64 `json:"priceYesterday"`
	Volume     float64 `json:"qTotTran5J"`
	TradeCount float64 `json:"zTotTran"`
}

type rawDailyBar struct {
	Date      time.Time
	Open      float64
	High      float64
	Low       float64
	Final     float64 // pClosing — قیمت پایانی
	Yesterday float64 // priceYesterday — مرجع روز بعد
	Volume    int64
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
	raw := make([]rawDailyBar, 0, len(payload.ClosingPriceDaily))
	seen := map[string]struct{}{}
	for _, row := range payload.ClosingPriceDaily {
		if row.TradeCount == 0 && row.Volume == 0 {
			continue
		}
		day, err := parseDEven(row.DEven)
		if err != nil {
			continue
		}
		final := row.Close
		if final <= 0 {
			final = row.Last
		}
		if final <= 0 {
			continue
		}
		open := row.Open
		high := row.High
		low := row.Low
		if open <= 0 {
			open = final
		}
		if high <= 0 {
			high = final
		}
		if low <= 0 {
			low = final
		}
		key := day.Format("2006-01-02")
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		vol, _ := positiveInt(row.Volume)
		raw = append(raw, rawDailyBar{
			Date:      day,
			Open:      open,
			High:      high,
			Low:       low,
			Final:     final,
			Yesterday: row.Yesterday,
			Volume:    vol,
		})
	}
	if len(raw) == 0 {
		return nil, fmt.Errorf("no usable daily history rows")
	}
	sort.Slice(raw, func(i, j int) bool { return raw[i].Date.Before(raw[j].Date) })
	rawClose := make([]float64, len(raw))
	for i, bar := range raw {
		rawClose[i] = bar.Final
	}
	adjustClosingPrices(raw)

	out := make([]domain.Bar, 0, len(raw))
	for i, bar := range raw {
		closePx := roundPrice(bar.Final)
		if closePx <= 0 {
			continue
		}
		open := roundPrice(bar.Open)
		high := roundPrice(bar.High)
		low := roundPrice(bar.Low)
		if open <= 0 {
			open = closePx
		}
		if high <= 0 {
			high = closePx
		}
		if low <= 0 {
			low = closePx
		}
		item := domain.Bar{
			Date:   bar.Date,
			Open:   open,
			High:   high,
			Low:    low,
			Close:  closePx,
			Scale:  0,
			Volume: bar.Volume,
		}
		if rawPx := roundPrice(rawClose[i]); rawPx > 0 {
			item.CloseRaw = rawPx
		}
		out = append(out, item)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no usable daily history rows")
	}
	return out, nil
}

// adjustClosingPrices applies the finpy-tse price-adjustment chain so Close is
// adjusted closing (قیمت پایانی تعدیل‌شده / Adj Final). The newest bar stays at
// the raw closing level; earlier bars are scaled across capital-increase and
// dividend gaps using next-day priceYesterday / today pClosing.
func adjustClosingPrices(bars []rawDailyBar) {
	n := len(bars)
	if n == 0 {
		return
	}
	coef := make([]float64, n)
	for i := 0; i < n; i++ {
		coef[i] = 1
		if i+1 >= n {
			continue
		}
		final := bars[i].Final
		nextYesterday := bars[i+1].Yesterday
		if final <= 0 || nextYesterday <= 0 {
			continue
		}
		ratio := nextYesterday / final
		if ratio <= 0 || math.IsNaN(ratio) || math.IsInf(ratio, 0) {
			continue
		}
		coef[i] = ratio
	}
	adj := 1.0
	for i := n - 1; i >= 0; i-- {
		adj *= coef[i]
		if adj <= 0 || math.IsNaN(adj) || math.IsInf(adj, 0) {
			adj = 1
		}
		bars[i].Open *= adj
		bars[i].High *= adj
		bars[i].Low *= adj
		bars[i].Final *= adj
	}
}

func roundPrice(v float64) int64 {
	if v <= 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return int64(math.Round(v))
}

func parseDEven(v int) (time.Time, error) {
	if v < 19000101 {
		return time.Time{}, fmt.Errorf("invalid dEven")
	}
	return time.Parse("20060102", fmt.Sprintf("%08d", v))
}
