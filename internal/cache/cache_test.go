package cache

import (
	"testing"
	"time"

	"github.com/avent/market-data/internal/domain"
)

func TestTTLCacheExpiration(t *testing.T) {
	c := NewTTL(30 * time.Second)
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	c.SetNow(func() time.Time { return now })

	price := domain.Price{Symbol: "usd", Value: 2877500, UpdatedAt: now}
	c.Set("usd", price)

	got, ok, fresh := c.Get("usd")
	if !ok || !fresh || got.Value != 2877500 {
		t.Fatalf("expected fresh cache hit")
	}

	now = now.Add(31 * time.Second)
	_, ok, fresh = c.Get("usd")
	if !ok || fresh {
		t.Fatal("expected expired but present cache entry")
	}
}
