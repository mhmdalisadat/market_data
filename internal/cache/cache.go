package cache

import (
	"sync"
	"time"

	"github.com/avent/market-data/internal/domain"
)

type entry struct {
	price     domain.Price
	storedAt  time.Time
	expiresAt time.Time
}

// TTLCache stores the last successful quote per symbol.
type TTLCache struct {
	ttl time.Duration
	mu  sync.RWMutex
	m   map[string]entry
	now func() time.Time
}

func NewTTL(ttl time.Duration) *TTLCache {
	return &TTLCache{
		ttl: ttl,
		m:   make(map[string]entry),
		now: time.Now,
	}
}

func (c *TTLCache) SetNow(now func() time.Time) {
	c.now = now
}

func (c *TTLCache) Get(symbol string) (domain.Price, bool, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	e, ok := c.m[symbol]
	if !ok {
		return domain.Price{}, false, false
	}
	fresh := !c.now().After(e.expiresAt)
	return e.price, true, fresh
}

func (c *TTLCache) Set(symbol string, price domain.Price) {
	now := c.now()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[symbol] = entry{
		price:     price,
		storedAt:  now,
		expiresAt: now.Add(c.ttl),
	}
}

func (c *TTLCache) LastSuccess(symbol string) (time.Time, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	e, ok := c.m[symbol]
	if !ok {
		return time.Time{}, false
	}
	return e.price.UpdatedAt, true
}
