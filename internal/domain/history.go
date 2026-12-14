package domain

import "time"

// Bar is one daily OHLC candle. Close is the comparison price.
// Values use the same integer+scale convention as Price.
type Bar struct {
	Date   time.Time `json:"date"`
	Open   int64     `json:"open"`
	High   int64     `json:"high"`
	Low    int64     `json:"low"`
	Close  int64     `json:"close"`
	Scale  int       `json:"-"`
	Volume int64     `json:"volume,omitempty"`
}

// History is the consumer-facing daily series for one symbol.
type History struct {
	Symbol   string       `json:"symbol"`
	Name     string       `json:"name"`
	Category Category     `json:"category"`
	Currency string       `json:"currency"`
	Unit     string       `json:"unit"`
	Provider string       `json:"provider"`
	From     string       `json:"from"`
	To       string       `json:"to"`
	Bars     []HistoryBar `json:"bars"`
}

// HistoryBar is a decimal daily candle for API clients.
type HistoryBar struct {
	Date   string `json:"date"`
	Open   string `json:"open"`
	High   string `json:"high"`
	Low    string `json:"low"`
	Close  string `json:"close"`
	Volume int64  `json:"volume,omitempty"`
}

func HistoryFromBars(asset Asset, provider string, bars []Bar, from, to time.Time) History {
	out := History{
		Symbol:   asset.Symbol,
		Name:     asset.Name,
		Category: asset.Category,
		Currency: asset.Currency,
		Unit:     asset.Unit,
		Provider: provider,
		From:     from.Format("2006-01-02"),
		To:       to.Format("2006-01-02"),
		Bars:     make([]HistoryBar, 0, len(bars)),
	}
	for _, bar := range bars {
		out.Bars = append(out.Bars, HistoryBar{
			Date:   bar.Date.Format("2006-01-02"),
			Open:   FormatPrice(bar.Open, bar.Scale),
			High:   FormatPrice(bar.High, bar.Scale),
			Low:    FormatPrice(bar.Low, bar.Scale),
			Close:  FormatPrice(bar.Close, bar.Scale),
			Volume: bar.Volume,
		})
	}
	return out
}
