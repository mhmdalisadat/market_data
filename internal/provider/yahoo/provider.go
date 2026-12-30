package yahoo

import (
	"context"
	"fmt"
	"time"

	"golang.org/x/sync/errgroup"
	"golang.org/x/sync/singleflight"

	"github.com/avent/market-data/internal/domain"
	"github.com/avent/market-data/internal/observability"
)

const Name = "yahoo"

type Provider struct {
	client  *Client
	metrics *observability.Metrics
	now     func() time.Time
	group   singleflight.Group
}

func NewProvider(client *Client, metrics *observability.Metrics) *Provider {
	return &Provider{
		client:  client,
		metrics: metrics,
		now:     time.Now,
	}
}

func (p *Provider) Name() string { return Name }

func (p *Provider) Fetch(ctx context.Context, asset domain.Asset) (domain.Price, error) {
	symbol, ok := asset.SourceID(Name)
	if !ok {
		return domain.Price{}, fmt.Errorf("%w: missing yahoo identifier for %s", domain.ErrProviderFailure, asset.Symbol)
	}
	v, err, _ := p.group.Do("quote:"+symbol, func() (any, error) {
		return p.fetchQuote(ctx, asset, symbol)
	})
	if err != nil {
		return domain.Price{}, err
	}
	return v.(domain.Price), nil
}

func (p *Provider) FetchBatch(ctx context.Context, assets []domain.Asset) (map[string]domain.Price, error) {
	out := make(map[string]domain.Price, len(assets))
	type result struct {
		price domain.Price
		err   error
	}
	results := make([]result, len(assets))

	// Bound simultaneous chart requests while the client spaces out request starts.
	var group errgroup.Group
	group.SetLimit(4)
	for i, asset := range assets {
		group.Go(func() error {
			price, err := p.Fetch(ctx, asset)
			results[i] = result{price: price, err: err}
			return nil
		})
	}
	_ = group.Wait()

	var firstErr error
	for i, result := range results {
		if result.err != nil {
			if firstErr == nil {
				firstErr = result.err
			}
			continue
		}
		out[assets[i].Symbol] = result.price
	}
	if len(out) == 0 && firstErr != nil {
		return out, firstErr
	}
	return out, nil
}

func (p *Provider) History(ctx context.Context, asset domain.Asset) ([]domain.Bar, error) {
	symbol, ok := asset.SourceID(Name)
	if !ok {
		return nil, fmt.Errorf("%w: missing yahoo identifier for %s", domain.ErrProviderFailure, asset.Symbol)
	}
	// Yahoo's range=max with interval=1d can silently downgrade to sparse
	// monthly/quarterly points. Use an explicit daily period for all-time
	// history, then fall back to known daily ranges if the wide request fails.
	var lastErr error
	start := time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)
	end := p.now().UTC().Add(24 * time.Hour)
	requests := []func(context.Context) ([]byte, error){
		func(ctx context.Context) ([]byte, error) { return p.client.GetChartPeriod(ctx, symbol, start, end) },
	}
	for _, rangeSpec := range []string{"5y", "2y", "1y", "6mo"} {
		requestedRange := rangeSpec
		requests = append(requests, func(ctx context.Context) ([]byte, error) {
			return p.client.GetChart(ctx, symbol, requestedRange)
		})
	}
	for _, request := range requests {
		start := p.now()
		body, err := request(ctx)
		elapsed := p.now().Sub(start)
		if p.metrics != nil {
			p.metrics.ObserveProvider(Name, elapsed, err)
		}
		if err != nil {
			lastErr = err
			continue
		}
		bars, parseErr := ParseHistory(body)
		if parseErr != nil {
			lastErr = parseErr
			continue
		}
		return bars, nil
	}
	if p.metrics != nil {
		p.metrics.IncProviderFailure(Name, asset.Symbol)
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("empty yahoo history")
	}
	return nil, fmt.Errorf("%w: %v", domain.ErrProviderFailure, lastErr)
}

func (p *Provider) fetchQuote(ctx context.Context, asset domain.Asset, symbol string) (domain.Price, error) {
	start := p.now()
	body, err := p.client.GetChart(ctx, symbol, "5d")
	elapsed := p.now().Sub(start)
	if p.metrics != nil {
		p.metrics.ObserveProvider(Name, elapsed, err)
	}
	if err != nil {
		if p.metrics != nil {
			p.metrics.IncProviderFailure(Name, asset.Symbol)
		}
		return domain.Price{}, fmt.Errorf("%w: %v", domain.ErrProviderFailure, err)
	}
	parsed, err := ParseQuote(body)
	if err != nil {
		if p.metrics != nil {
			p.metrics.IncProviderFailure(Name, asset.Symbol)
			p.metrics.ObserveProvider(Name, elapsed, err)
		}
		return domain.Price{}, fmt.Errorf("%w: %v", domain.ErrProviderFailure, err)
	}
	now := p.now().UTC()
	currency := parsed.Currency
	if currency == "" {
		currency = asset.Currency
	}
	unit := asset.Unit
	if unit == "" {
		unit = "point"
	}
	price := domain.Price{
		Symbol:          asset.Symbol,
		Value:           parsed.Value,
		Scale:           parsed.Scale,
		Currency:        currency,
		Unit:            unit,
		Provider:        Name,
		FetchedAt:       now,
		IngestedAt:      now,
		UpdatedAt:       now,
		SourceUpdatedAt: parsed.SourceUpdatedAt,
		Status:          domain.StatusOK,
	}
	if err := price.Validate(); err != nil {
		return domain.Price{}, fmt.Errorf("%w: %v", domain.ErrProviderFailure, err)
	}
	return price, nil
}
