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

func TestPriceValidateRejectsFloatLikeInvalidValues(t *testing.T) {
	p := Price{Symbol: "gold_18k", Value: 0, Scale: 0, Currency: "IRR", Unit: "gram", Provider: "tgju", FetchedAt: time.Now()}
	if err := p.Validate(); err == nil {
		t.Fatal("expected invalid price")
	}
}
