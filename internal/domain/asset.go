package domain

import "strings"

// Category is a consumer-facing market group. It is independent of any provider.
type Category string

const (
	CategoryGold     Category = "gold"
	CategorySilver   Category = "silver"
	CategoryMetal    Category = "metal"
	CategoryCurrency Category = "currency"
	CategoryCrypto   Category = "crypto"
	CategoryIndex    Category = "index"
	CategoryStock    Category = "stock"
)

func (c Category) Valid() bool {
	switch c {
	case CategoryGold, CategorySilver, CategoryMetal, CategoryCurrency, CategoryCrypto, CategoryIndex, CategoryStock:
		return true
	default:
		return false
	}
}

// Asset is a market instrument known to this service.
// SourceIDs maps a provider name to that provider's identifier.
// Consumers should use Symbol; source identifiers stay inside the provider boundary.
type Asset struct {
	ID        string            `json:"id"`
	Symbol    string            `json:"symbol"`
	Name      string            `json:"name"`
	Category  Category          `json:"category"`
	Market    string            `json:"market,omitempty"`
	Sector    string            `json:"sector,omitempty"`
	Ticker    string            `json:"ticker,omitempty"`
	SourceIDs map[string]string `json:"-"`
	Currency  string            `json:"currency"`
	Unit      string            `json:"unit"`
}

func (a Asset) SourceID(provider string) (string, bool) {
	if a.SourceIDs == nil {
		return "", false
	}
	id, ok := a.SourceIDs[provider]
	return id, ok && id != ""
}

func NormalizeSymbol(symbol string) string {
	return strings.ToLower(strings.TrimSpace(symbol))
}
