package tsetmc

import (
	"context"
	"fmt"
	"time"

	"golang.org/x/sync/singleflight"

	"github.com/avent/market-data/internal/domain"
	"github.com/avent/market-data/internal/observability"
)

const Name = "tsetmc"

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
	prices, err := p.FetchBatch(ctx, []domain.Asset{asset})
	if err != nil {
		return domain.Price{}, err
	}
	price, ok := prices[asset.Symbol]
	if !ok {
		return domain.Price{}, fmt.Errorf("%w: no tsetmc quote for %s", domain.ErrProviderFailure, asset.Symbol)
	}
	return price, nil
}

func (p *Provider) FetchBatch(ctx context.Context, assets []domain.Asset) (map[string]domain.Price, error) {
	out := make(map[string]domain.Price, len(assets))
	if len(assets) == 0 {
		return out, nil
	}

	quotes, err := p.loadQuotes(ctx)
	if err != nil {
		for _, asset := range assets {
			if p.metrics != nil {
				p.metrics.IncProviderFailure(Name, asset.Symbol)
			}
		}
		return out, fmt.Errorf("%w: %v", domain.ErrProviderFailure, err)
	}

	now := p.now().UTC()
	var firstErr error
	for _, asset := range assets {
		price, convErr := p.priceFor(asset, quotes, now)
		if convErr != nil {
			if firstErr == nil {
				firstErr = convErr
			}
			if p.metrics != nil {
				p.metrics.IncProviderFailure(Name, asset.Symbol)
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

func (p *Provider) loadQuotes(ctx context.Context) (map[string]Quote, error) {
	v, err, _ := p.group.Do("marketwatch", func() (any, error) {
		start := p.now()
		body, fetchErr := p.client.GetMarketWatch(ctx)
		elapsed := p.now().Sub(start)
		if p.metrics != nil {
			p.metrics.ObserveProvider(Name, elapsed, fetchErr)
		}
		if fetchErr != nil {
			return nil, fetchErr
		}
		parsed, parseErr := ParseMarketWatch(body, p.now(), p.loc)
		if parseErr != nil {
			if p.metrics != nil {
				p.metrics.ObserveProvider(Name, elapsed, parseErr)
			}
			return nil, parseErr
		}
		return parsed, nil
	})
	if err != nil {
		return nil, err
	}
	return v.(map[string]Quote), nil
}

func (p *Provider) priceFor(asset domain.Asset, quotes map[string]Quote, now time.Time) (domain.Price, error) {
	ticker, ok := asset.SourceID(Name)
	if !ok {
		return domain.Price{}, fmt.Errorf("%w: missing tsetmc identifier for %s", domain.ErrProviderFailure, asset.Symbol)
	}
	quote, ok := quotes[NormalizeTicker(ticker)]
	if !ok {
		return domain.Price{}, fmt.Errorf("%w: ticker %s not in market watch", domain.ErrProviderFailure, ticker)
	}
	price := domain.Price{
		Symbol:          asset.Symbol,
		Value:           quote.Value,
		Scale:           quote.Scale,
		Currency:        asset.Currency,
		Unit:            asset.Unit,
		Provider:        Name,
		FetchedAt:       now,
		IngestedAt:      now,
		UpdatedAt:       now,
		SourceUpdatedAt: quote.SourceUpdatedAt,
		Status:          domain.StatusOK,
	}
	if price.Currency == "" {
		price.Currency = "IRR"
	}
	if price.Unit == "" {
		price.Unit = "share"
	}
	if err := price.Validate(); err != nil {
		return domain.Price{}, fmt.Errorf("%w: %v", domain.ErrProviderFailure, err)
	}
	return price, nil
}
