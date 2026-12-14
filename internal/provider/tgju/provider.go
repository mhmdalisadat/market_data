package tgju

import (
	"context"
	"fmt"
	"time"

	"golang.org/x/sync/singleflight"

	"github.com/avent/market-data/internal/domain"
	"github.com/avent/market-data/internal/observability"
)

const Name = "tgju"

type Provider struct {
	client  *Client
	metrics *observability.Metrics
	now     func() time.Time
	loc     *time.Location
	group   singleflight.Group
}

func NewProvider(client *Client, metrics *observability.Metrics) *Provider {
	loc, err := time.LoadLocation("Asia/Tehran")
	if err != nil {
		loc = time.FixedZone("IRST", 3*3600+30*60)
	}
	return &Provider{
		client:  client,
		metrics: metrics,
		now:     time.Now,
		loc:     loc,
	}
}

func (p *Provider) Name() string { return Name }

func (p *Provider) Fetch(ctx context.Context, asset domain.Asset) (domain.Price, error) {
	profileID, ok := asset.SourceID(Name)
	if !ok {
		return domain.Price{}, fmt.Errorf("%w: missing tgju identifier for %s", domain.ErrProviderFailure, asset.Symbol)
	}

	v, err, _ := p.group.Do(profileID, func() (any, error) {
		return p.fetchProfile(ctx, asset, profileID)
	})
	if err != nil {
		return domain.Price{}, err
	}
	return v.(domain.Price), nil
}

func (p *Provider) FetchBatch(ctx context.Context, assets []domain.Asset) (map[string]domain.Price, error) {
	out := make(map[string]domain.Price, len(assets))
	var firstErr error
	for _, asset := range assets {
		price, err := p.Fetch(ctx, asset)
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		out[asset.Symbol] = price
	}
	if len(out) == 0 && firstErr != nil {
		return out, firstErr
	}
	return out, nil
}

func (p *Provider) History(ctx context.Context, asset domain.Asset) ([]domain.Bar, error) {
	profileID, ok := asset.SourceID(Name)
	if !ok {
		return nil, fmt.Errorf("%w: missing tgju identifier for %s", domain.ErrProviderFailure, asset.Symbol)
	}
	start := p.now()
	body, err := p.client.GetHistory(ctx, profileID)
	elapsed := p.now().Sub(start)
	if p.metrics != nil {
		p.metrics.ObserveProvider(Name, elapsed, err)
	}
	if err != nil {
		if p.metrics != nil {
			p.metrics.IncProviderFailure(Name, asset.Symbol)
		}
		return nil, fmt.Errorf("%w: %v", domain.ErrProviderFailure, err)
	}
	bars, err := ParseHistory(body)
	if err != nil {
		if p.metrics != nil {
			p.metrics.IncProviderFailure(Name, asset.Symbol)
		}
		return nil, fmt.Errorf("%w: %v", domain.ErrProviderFailure, err)
	}
	return bars, nil
}

func (p *Provider) fetchProfile(ctx context.Context, asset domain.Asset, profileID string) (domain.Price, error) {
	start := p.now()
	body, err := p.client.GetProfile(ctx, profileID)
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

	parsed, err := ParseProfile(body, p.now(), p.loc)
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
	unit := parsed.Unit
	if unit == "" {
		unit = asset.Unit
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
