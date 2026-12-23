package domain

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Freshness describes whether a quoted price is current.
type Freshness string

const (
	FreshnessFresh       Freshness = "fresh"
	FreshnessStale       Freshness = "stale"
	FreshnessUnavailable Freshness = "unavailable"
)

// Status is the last known quote state for an asset.
type Status string

const (
	StatusOK          Status = "ok"
	StatusStale       Status = "stale"
	StatusUnavailable Status = "unavailable"
)

// Price is a normalized market quote.
// Value is an integer in the smallest unit implied by Scale:
// actual = Value / 10^Scale. float64 is never used.
//
// FetchedAt is when the provider response was received.
// IngestedAt is when this service accepted the quote.
// UpdatedAt is the last successful ingestion time.
// SourceUpdatedAt is the upstream trade/update time when it can be parsed.
type Price struct {
	Symbol          string    `json:"symbol"`
	Value           int64     `json:"price"`
	Scale           int       `json:"scale"`
	Currency        string    `json:"currency"`
	Unit            string    `json:"unit"`
	Provider        string    `json:"provider"`
	FetchedAt       time.Time `json:"fetched_at"`
	IngestedAt      time.Time `json:"ingested_at"`
	UpdatedAt       time.Time `json:"updated_at"`
	SourceUpdatedAt time.Time `json:"source_updated_at,omitempty"`
	Status          Status    `json:"status"`
}

func (p Price) Validate() error {
	if p.Symbol == "" {
		return fmt.Errorf("%w: empty symbol", ErrInvalidPrice)
	}
	if p.Value <= 0 {
		return fmt.Errorf("%w: non-positive value", ErrInvalidPrice)
	}
	if p.Scale < 0 || p.Scale > 12 {
		return fmt.Errorf("%w: scale out of range", ErrInvalidPrice)
	}
	if p.Currency == "" {
		return fmt.Errorf("%w: empty currency", ErrInvalidPrice)
	}
	if p.Unit == "" {
		return fmt.Errorf("%w: empty unit", ErrInvalidPrice)
	}
	if p.Provider == "" {
		return fmt.Errorf("%w: empty provider", ErrInvalidPrice)
	}
	if p.FetchedAt.IsZero() {
		return fmt.Errorf("%w: missing fetched_at", ErrInvalidPrice)
	}
	return nil
}

// FormatPrice converts an integer quote and scale into the decimal price.
// 372594 with scale 2 becomes 3725.94.
func FormatPrice(value int64, scale int) string {
	if scale <= 0 {
		return strconv.FormatInt(value, 10)
	}
	negative := value < 0
	if negative {
		value = -value
	}
	digits := strconv.FormatInt(value, 10)
	if len(digits) <= scale {
		digits = strings.Repeat("0", scale-len(digits)+1) + digits
	}
	cut := len(digits) - scale
	out := digits[:cut] + "." + digits[cut:]
	if negative {
		return "-" + out
	}
	return out
}

// Quote is the consumer-facing price payload, including asset metadata and freshness.
// Price is the decimal market price. The service applies scale before returning it.
type Quote struct {
	Symbol          string       `json:"symbol"`
	Name            string       `json:"name"`
	Category        Category     `json:"category"`
	Market          string       `json:"market,omitempty"`
	Sector          string       `json:"sector,omitempty"`
	Ticker          string       `json:"ticker,omitempty"`
	Price           *json.Number `json:"price"`
	Currency        string       `json:"currency"`
	Unit            string       `json:"unit"`
	Provider        string       `json:"provider,omitempty"`
	FetchedAt       *time.Time   `json:"fetched_at,omitempty"`
	IngestedAt      *time.Time   `json:"ingested_at,omitempty"`
	UpdatedAt       *time.Time   `json:"updated_at,omitempty"`
	SourceUpdatedAt *time.Time   `json:"source_updated_at,omitempty"`
	Freshness       Freshness    `json:"freshness"`
	Status          Status       `json:"status"`
}

func QuoteFromPrice(asset Asset, price Price, freshness Freshness) Quote {
	formatted := json.Number(FormatPrice(price.Value, price.Scale))
	fetched := price.FetchedAt
	ingested := price.IngestedAt
	updated := price.UpdatedAt
	q := Quote{
		Symbol:     asset.Symbol,
		Name:       asset.Name,
		Category:   asset.Category,
		Market:     asset.Market,
		Sector:     asset.Sector,
		Ticker:     asset.Ticker,
		Price:      &formatted,
		Currency:   price.Currency,
		Unit:       price.Unit,
		Provider:   price.Provider,
		FetchedAt:  &fetched,
		IngestedAt: &ingested,
		UpdatedAt:  &updated,
		Freshness:  freshness,
		Status:     price.Status,
	}
	if !price.SourceUpdatedAt.IsZero() {
		src := price.SourceUpdatedAt
		q.SourceUpdatedAt = &src
	}
	if freshness == FreshnessStale {
		q.Status = StatusStale
	}
	return q
}

func UnavailableQuote(asset Asset) Quote {
	return Quote{
		Symbol:    asset.Symbol,
		Name:      asset.Name,
		Category:  asset.Category,
		Market:    asset.Market,
		Sector:    asset.Sector,
		Ticker:    asset.Ticker,
		Currency:  asset.Currency,
		Unit:      asset.Unit,
		Freshness: FreshnessUnavailable,
		Status:    StatusUnavailable,
	}
}
