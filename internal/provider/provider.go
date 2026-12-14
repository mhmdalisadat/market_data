package provider

import (
	"context"

	"github.com/avent/market-data/internal/domain"
)

// Provider fetches a normalized price for a registered asset.
// Implementations own all upstream identifiers, URLs, and parsing rules.
type Provider interface {
	Name() string
	Fetch(ctx context.Context, asset domain.Asset) (domain.Price, error)
}

// BatchProvider is optional. The application service uses it when present
// to avoid one upstream request per asset.
type BatchProvider interface {
	Provider
	FetchBatch(ctx context.Context, assets []domain.Asset) (map[string]domain.Price, error)
}

// HistoryProvider is optional. Comparison tools use daily candles from this interface.
type HistoryProvider interface {
	Provider
	History(ctx context.Context, asset domain.Asset) ([]domain.Bar, error)
}
