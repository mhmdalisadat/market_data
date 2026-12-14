package tgju

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/avent/market-data/internal/domain"
)

type historyTable struct {
	Data [][]string `json:"data"`
}

// ParseHistory reads TGJU daily OHLC rows.
// Columns: open, low, high, close, change, change%, Gregorian date, Jalali date.
func ParseHistory(body []byte) ([]domain.Bar, error) {
	var table historyTable
	if err := json.Unmarshal(body, &table); err != nil {
		return nil, fmt.Errorf("parse history: %w", err)
	}
	if len(table.Data) == 0 {
		return nil, fmt.Errorf("empty history")
	}
	out := make([]domain.Bar, 0, len(table.Data))
	seen := map[string]struct{}{}
	for _, row := range table.Data {
		if len(row) < 7 {
			continue
		}
		day, err := time.Parse("2006/01/02", strings.TrimSpace(row[6]))
		if err != nil {
			continue
		}
		open, openScale, err := ParseDecimal(row[0])
		if err != nil {
			continue
		}
		low, lowScale, err := ParseDecimal(row[1])
		if err != nil {
			continue
		}
		high, highScale, err := ParseDecimal(row[2])
		if err != nil {
			continue
		}
		closePx, closeScale, err := ParseDecimal(row[3])
		if err != nil {
			continue
		}
		scale := closeScale
		if openScale > scale {
			scale = openScale
		}
		if highScale > scale {
			scale = highScale
		}
		if lowScale > scale {
			scale = lowScale
		}
		key := day.Format("2006-01-02")
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, domain.Bar{
			Date:  day,
			Open:  rescale(open, openScale, scale),
			High:  rescale(high, highScale, scale),
			Low:   rescale(low, lowScale, scale),
			Close: rescale(closePx, closeScale, scale),
			Scale: scale,
		})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no usable history rows")
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Date.Before(out[j].Date) })
	return out, nil
}

func rescale(value int64, from, to int) int64 {
	for from < to {
		value *= 10
		from++
	}
	return value
}
