package tsetmc

import (
	"encoding/json"
	"fmt"
)

type instrumentSearchResponse struct {
	InstrumentSearch []instrumentSearchRow `json:"instrumentSearch"`
}

type instrumentSearchRow struct {
	InsCode string `json:"insCode"`
	Ticker  string `json:"lVal18AFC"`
	Name    string `json:"lVal30"`
	Flow    int    `json:"flow"`
}

// ParseInstrumentSearch extracts ranked instrument candidates for a Persian ticker.
func ParseInstrumentSearch(body []byte) ([]instrumentSearchRow, error) {
	var payload instrumentSearchResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("parse instrument search: %w", err)
	}
	return payload.InstrumentSearch, nil
}

// SelectInsCodes returns preferred instrument codes for ticker from search hits.
// Exact ticker matches only; skips derivatives (flow 3).
// Order preserves TSETMC ranking (active listing first).
func SelectInsCodes(ticker string, hits []instrumentSearchRow) []string {
	want := NormalizeTicker(ticker)
	if want == "" {
		return nil
	}
	out := make([]string, 0, 2)
	seen := map[string]struct{}{}
	for _, hit := range hits {
		got := NormalizeTicker(hit.Ticker)
		if got != want || hit.InsCode == "" {
			continue
		}
		if hit.Flow == 3 {
			continue
		}
		if _, ok := seen[hit.InsCode]; ok {
			continue
		}
		seen[hit.InsCode] = struct{}{}
		out = append(out, hit.InsCode)
	}
	return out
}

// LatestHistoryDay returns the newest dEven in a daily-history payload (0 if none).
func LatestHistoryDay(body []byte) int {
	var payload dailyHistoryResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		return 0
	}
	best := 0
	for _, row := range payload.ClosingPriceDaily {
		if row.DEven > best {
			best = row.DEven
		}
	}
	return best
}
