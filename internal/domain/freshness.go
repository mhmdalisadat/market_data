package domain

import "time"

// ClassifyFreshness never reports stale data as fresh.
func ClassifyFreshness(updatedAt time.Time, now time.Time, ttl time.Duration, maxStale time.Duration) Freshness {
	if updatedAt.IsZero() {
		return FreshnessUnavailable
	}
	age := now.Sub(updatedAt)
	if age <= ttl {
		return FreshnessFresh
	}
	if maxStale > 0 && age > maxStale {
		return FreshnessUnavailable
	}
	return FreshnessStale
}
