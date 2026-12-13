package domain

import (
	"testing"
	"time"
)

func TestClassifyFreshness(t *testing.T) {
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	ttl := 30 * time.Second
	maxStale := 15 * time.Minute

	if got := ClassifyFreshness(time.Time{}, now, ttl, maxStale); got != FreshnessUnavailable {
		t.Fatalf("zero time: got %s", got)
	}
	if got := ClassifyFreshness(now.Add(-10*time.Second), now, ttl, maxStale); got != FreshnessFresh {
		t.Fatalf("fresh: got %s", got)
	}
	if got := ClassifyFreshness(now.Add(-2*time.Minute), now, ttl, maxStale); got != FreshnessStale {
		t.Fatalf("stale: got %s", got)
	}
	if got := ClassifyFreshness(now.Add(-20*time.Minute), now, ttl, maxStale); got != FreshnessUnavailable {
		t.Fatalf("expired stale: got %s", got)
	}
}

func TestFormatPrice(t *testing.T) {
	if got := FormatPrice(372594, 2); got != "3725.94" {
		t.Fatalf("gold ounce: %s", got)
	}
	if got := FormatPrice(2885000, 0); got != "2885000" {
		t.Fatalf("usd: %s", got)
	}
	if got := FormatPrice(5389, 3); got != "5.389" {
		t.Fatalf("copper: %s", got)
	}
	if got := FormatPrice(5, 2); got != "0.05" {
		t.Fatalf("fraction: %s", got)
	}
}

func TestQuoteFromPriceUsesDecimalPrice(t *testing.T) {
	asset := Asset{Symbol: "gold_ounce", Name: "Gold Ounce", Category: CategoryGold, Currency: "USD", Unit: "ounce"}
	price := Price{Value: 372594, Scale: 2, Currency: "USD", Unit: "ounce", Provider: "tgju"}
	q := QuoteFromPrice(asset, price, FreshnessFresh)
	if q.Price == nil || q.Price.String() != "3725.94" {
		t.Fatalf("quote price %+v", q.Price)
	}
}

func TestPriceValidateRejectsFloatLikeInvalidValues(t *testing.T) {
	p := Price{Symbol: "gold_18k", Value: 0, Scale: 0, Currency: "IRR", Unit: "gram", Provider: "tgju", FetchedAt: time.Now()}
	if err := p.Validate(); err == nil {
		t.Fatal("expected invalid price")
	}
}
