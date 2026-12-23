package tsetmc

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode"
)

type marketWatchResponse struct {
	MarketWatch []marketWatchRow `json:"marketwatch"`
}

type marketWatchRow struct {
	Ticker  string  `json:"lva"`
	Name    string  `json:"lvc"`
	InsCode string  `json:"insCode"`
	Last    float64 `json:"pdv"`
	Closing float64 `json:"pcl"`
	HEven   int     `json:"hEven"`
}

// Quote is one normalized TSETMC instrument snapshot.
type Quote struct {
	Ticker          string
	Name            string
	Value           int64
	Scale           int
	SourceUpdatedAt time.Time
}

func ParseMarketWatch(body []byte, now time.Time, loc *time.Location) (map[string]Quote, error) {
	var payload marketWatchResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("parse market watch: %w", err)
	}
	if len(payload.MarketWatch) == 0 {
		return nil, fmt.Errorf("empty market watch")
	}
	out := make(map[string]Quote, len(payload.MarketWatch))
	for _, row := range payload.MarketWatch {
		ticker := NormalizeTicker(row.Ticker)
		if ticker == "" {
			continue
		}
		value, ok := quoteValue(row.Last, row.Closing)
		if !ok {
			continue
		}
		out[ticker] = Quote{
			Ticker:          ticker,
			Name:            strings.TrimSpace(row.Name),
			Value:           value,
			Scale:           0,
			SourceUpdatedAt: parseHEven(row.HEven, now, loc),
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no usable market watch quotes")
	}
	return out, nil
}

func parseClosingPriceInfo(body []byte, loc *time.Location) (Quote, error) {
	var response struct {
		ClosingPriceInfo struct {
			Date    int     `json:"dEven"`
			Time    int     `json:"hEven"`
			Last    float64 `json:"pDrCotVal"`
			Closing float64 `json:"pClosing"`
		} `json:"closingPriceInfo"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return Quote{}, fmt.Errorf("parse closing price info: %w", err)
	}

	row := response.ClosingPriceInfo
	value, ok := quoteValue(row.Last, row.Closing)
	if !ok {
		return Quote{}, fmt.Errorf("no usable instrument price")
	}
	quote := Quote{Value: value}
	if day, err := parseDEven(row.Date); err == nil {
		quote.SourceUpdatedAt = quoteTimeOnDay(row.Time, day, loc).UTC()
	}
	return quote, nil
}

func quoteValue(last, closing float64) (int64, bool) {
	if v, ok := positiveInt(last); ok {
		return v, true
	}
	return positiveInt(closing)
}

func positiveInt(v float64) (int64, bool) {
	if math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
		return 0, false
	}
	rounded := math.Round(v)
	if rounded <= 0 || rounded > math.MaxInt64 {
		return 0, false
	}
	return int64(rounded), true
}

func parseHEven(hEven int, now time.Time, loc *time.Location) time.Time {
	if loc == nil {
		loc = time.UTC
	}
	localNow := now.In(loc)
	candidate := quoteTimeOnDay(hEven, localNow, loc)
	if candidate.After(localNow.Add(2 * time.Hour)) {
		candidate = candidate.Add(-24 * time.Hour)
	}
	return candidate.UTC()
}

func quoteTimeOnDay(hEven int, day time.Time, loc *time.Location) time.Time {
	if hEven <= 0 {
		return time.Time{}
	}
	hour := hEven / 10000
	minute := (hEven / 100) % 100
	second := hEven % 100
	if hour > 23 || minute > 59 || second > 59 {
		return time.Time{}
	}
	return time.Date(day.Year(), day.Month(), day.Day(), hour, minute, second, 0, loc)
}

// NormalizeTicker maps Arabic yeh/kaf and spacing differences to one lookup key.
func NormalizeTicker(raw string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(raw) {
		switch r {
		case 'ي':
			b.WriteRune('ی')
		case 'ك':
			b.WriteRune('ک')
		case '\u200c', ' ':
			continue
		default:
			if unicode.IsSpace(r) {
				continue
			}
			b.WriteRune(r)
		}
	}
	return b.String()
}
