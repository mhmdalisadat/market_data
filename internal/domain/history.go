package domain

import "time"

// Bar is one daily OHLC candle. Close is the comparison price.
// CloseRaw is the unadjusted close when the provider distinguishes it
// from an adjusted series (TSETMC stocks). Zero means Close is already raw.
// Values use the same integer+scale convention as Price.
type Bar struct {
	Date     time.Time `json:"date"`
	Open     int64     `json:"open"`
	High     int64     `json:"high"`
	Low      int64     `json:"low"`
	Close    int64     `json:"close"`
	CloseRaw int64     `json:"close_raw,omitempty"`
	Scale    int       `json:"-"`
	Volume   int64     `json:"volume,omitempty"`
}

// History is the consumer-facing daily series for one symbol.
type History struct {
	Symbol    string       `json:"symbol"`
	Name      string       `json:"name"`
	Category  Category     `json:"category"`
	Currency  string       `json:"currency"`
	Unit      string       `json:"unit"`
	Provider  string       `json:"provider"`
	PriceType string       `json:"price_type"`
	Tradable  bool         `json:"tradable"`
	From      string       `json:"from"`
	To        string       `json:"to"`
	LastBar   string       `json:"last_bar,omitempty"`
	FetchedAt string       `json:"fetched_at,omitempty"`
	Bars      []HistoryBar `json:"bars"`
}

// HistoryBar is a decimal daily candle for API clients.
type HistoryBar struct {
	Date     string `json:"date"`
	Open     string `json:"open"`
	High     string `json:"high"`
	Low      string `json:"low"`
	Close    string `json:"close"`
	CloseRaw string `json:"close_raw,omitempty"`
	Volume   int64  `json:"volume,omitempty"`
}

const (
	PriceTypeClose         = "close"
	PriceTypeAdjustedClose = "adjusted_close"
)

func PriceTypeFor(asset Asset, provider string) string {
	if provider == "tsetmc" || asset.Category == CategoryStock {
		return PriceTypeAdjustedClose
	}
	return PriceTypeClose
}

func Tradable(asset Asset) bool {
	return asset.Category != CategoryIndex
}

func HistoryFromBars(asset Asset, provider string, bars []Bar, from, to time.Time) History {
	out := History{
		Symbol:    asset.Symbol,
		Name:      asset.Name,
		Category:  asset.Category,
		Currency:  asset.Currency,
		Unit:      asset.Unit,
		Provider:  provider,
		PriceType: PriceTypeFor(asset, provider),
		Tradable:  Tradable(asset),
		From:      from.Format("2006-01-02"),
		To:        to.Format("2006-01-02"),
		FetchedAt: time.Now().UTC().Format(time.RFC3339),
		Bars:      make([]HistoryBar, 0, len(bars)),
	}
	for _, bar := range bars {
		item := HistoryBar{
			Date:   bar.Date.Format("2006-01-02"),
			Open:   FormatPrice(bar.Open, bar.Scale),
			High:   FormatPrice(bar.High, bar.Scale),
			Low:    FormatPrice(bar.Low, bar.Scale),
			Close:  FormatPrice(bar.Close, bar.Scale),
			Volume: bar.Volume,
		}
		if bar.CloseRaw > 0 {
			item.CloseRaw = FormatPrice(bar.CloseRaw, bar.Scale)
		}
		out.Bars = append(out.Bars, item)
		out.LastBar = item.Date
	}
	return out
}
