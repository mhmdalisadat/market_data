package provider

import (
	"context"
	"fmt"
	"sync"

	"github.com/avent/market-data/internal/domain"
)

// Router dispatches each asset to the provider named in its source IDs.
type Router struct {
	providers []Provider
	byName    map[string]Provider
}

func NewRouter(providers ...Provider) (*Router, error) {
	if len(providers) == 0 {
		return nil, fmt.Errorf("at least one provider is required")
	}
	r := &Router{
		providers: make([]Provider, 0, len(providers)),
		byName:    make(map[string]Provider, len(providers)),
	}
	for _, p := range providers {
		if p == nil {
			return nil, fmt.Errorf("provider is nil")
		}
		name := p.Name()
		if name == "" {
			return nil, fmt.Errorf("provider name is required")
		}
		if _, exists := r.byName[name]; exists {
			return nil, fmt.Errorf("duplicate provider %s", name)
		}
		r.providers = append(r.providers, p)
		r.byName[name] = p
	}
	return r, nil
}

func (r *Router) Name() string { return "multi" }

func (r *Router) Fetch(ctx context.Context, asset domain.Asset) (domain.Price, error) {
	p, err := r.providerFor(asset)
	if err != nil {
		return domain.Price{}, err
	}
	return p.Fetch(ctx, asset)
}

func (r *Router) FetchBatch(ctx context.Context, assets []domain.Asset) (map[string]domain.Price, error) {
	out := make(map[string]domain.Price, len(assets))
	grouped := make(map[string][]domain.Asset)
	order := make([]string, 0)
	var firstErr error
	for _, asset := range assets {
		p, err := r.providerFor(asset)
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		name := p.Name()
		if _, seen := grouped[name]; !seen {
			order = append(order, name)
		}
		grouped[name] = append(grouped[name], asset)
	}

	type batchResult struct {
		prices map[string]domain.Price
		err    error
	}
	results := make([]batchResult, len(order))
	var group sync.WaitGroup
	for i, name := range order {
		group.Go(func() {
			prices, err := fetchProviderBatch(ctx, r.byName[name], grouped[name])
			results[i] = batchResult{prices: prices, err: err}
		})
	}
	group.Wait()

	for _, result := range results {
		if firstErr == nil {
			firstErr = result.err
		}
		for symbol, price := range result.prices {
			out[symbol] = price
		}
	}
	if len(out) == 0 && firstErr != nil {
		return out, firstErr
	}
	return out, nil
}

func fetchProviderBatch(ctx context.Context, p Provider, assets []domain.Asset) (map[string]domain.Price, error) {
	if batch, ok := p.(BatchProvider); ok {
		return batch.FetchBatch(ctx, assets)
	}
	prices := make(map[string]domain.Price, len(assets))
	var firstErr error
	for _, asset := range assets {
		price, err := p.Fetch(ctx, asset)
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		prices[asset.Symbol] = price
	}
	return prices, firstErr
}

func (r *Router) History(ctx context.Context, asset domain.Asset) ([]domain.Bar, error) {
	p, err := r.providerFor(asset)
	if err != nil {
		return nil, err
	}
	hp, ok := p.(HistoryProvider)
	if !ok {
		return nil, domain.ErrHistoryUnavailable
	}
	return hp.History(ctx, asset)
}

func (r *Router) providerFor(asset domain.Asset) (Provider, error) {
	for _, p := range r.providers {
		if _, ok := asset.SourceID(p.Name()); ok {
			return p, nil
		}
	}
	return nil, fmt.Errorf("%w: no provider registered for %s", domain.ErrProviderFailure, asset.Symbol)
}
