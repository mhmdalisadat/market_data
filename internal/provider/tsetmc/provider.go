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
		price, convErr := p.priceFor(ctx, asset, quotes, now)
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

func (p *Provider) History(ctx context.Context, asset domain.Asset) ([]domain.Bar, error) {
	ticker, ok := asset.SourceID(Name)
	if !ok {
		return nil, fmt.Errorf("%w: missing tsetmc identifier for %s", domain.ErrProviderFailure, asset.Symbol)
	}
	insCode, err := p.resolveInsCode(ctx, ticker)
	if err != nil {
		if p.metrics != nil {
			p.metrics.IncProviderFailure(Name, asset.Symbol)
		}
		return nil, fmt.Errorf("%w: %v", domain.ErrProviderFailure, err)
	}

	start := p.now()
	body, err := p.client.GetDailyHistory(ctx, insCode)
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
	bars, err := ParseDailyHistory(body)
	if err != nil {
		if p.metrics != nil {
			p.metrics.IncProviderFailure(Name, asset.Symbol)
		}
		return nil, fmt.Errorf("%w: %v", domain.ErrProviderFailure, err)
	}
	return bars, nil
}

func (p *Provider) resolveInsCode(ctx context.Context, ticker string) (string, error) {
	key := NormalizeTicker(ticker)
	codes, err := p.loadInsCodes(ctx)
	if err == nil {
		if insCode, ok := codes[key]; ok {
			return insCode, nil
		}
	}
	return p.searchInsCode(ctx, ticker)
}

func (p *Provider) searchInsCode(ctx context.Context, ticker string) (string, error) {
	key := "search:" + NormalizeTicker(ticker)
	v, err, _ := p.group.Do(key, func() (any, error) {
		body, fetchErr := p.client.GetInstrumentSearch(ctx, ticker)
		if fetchErr != nil {
			return "", fetchErr
		}
		hits, parseErr := ParseInstrumentSearch(body)
		if parseErr != nil {
			return "", parseErr
		}
		candidates := SelectInsCodes(ticker, hits)
		if len(candidates) == 0 {
			return "", fmt.Errorf("ticker %s not found in instrument search", ticker)
		}
		if len(candidates) == 1 {
			return candidates[0], nil
		}
		return p.pickFreshestInsCode(ctx, candidates)
	})
	if err != nil {
		return "", err
	}
	return v.(string), nil
}

func (p *Provider) pickFreshestInsCode(ctx context.Context, candidates []string) (string, error) {
	bestCode := candidates[0]
	bestDay := 0
	var lastErr error
	for _, code := range candidates {
		pageURL, err := p.client.DailyHistoryURL(code, 1)
		if err != nil {
			lastErr = err
			continue
		}
		body, err := p.client.getWithRetry(ctx, pageURL)
		if err != nil {
			lastErr = err
			continue
		}
		day := LatestHistoryDay(body)
		if day > bestDay {
			bestDay = day
			bestCode = code
		}
	}
	if bestDay == 0 && lastErr != nil {
		return "", lastErr
	}
	return bestCode, nil
}

func (p *Provider) loadInsCodes(ctx context.Context) (map[string]string, error) {
	v, err, _ := p.group.Do("inscodes", func() (any, error) {
		body, fetchErr := p.client.GetMarketWatch(ctx)
		if fetchErr != nil {
			return nil, fetchErr
		}
		return ParseInsCodes(body)
	})
	if err != nil {
		return nil, err
	}
	return v.(map[string]string), nil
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

func (p *Provider) fetchInstrumentQuote(ctx context.Context, ticker string) (Quote, error) {
	result, err, _ := p.group.Do("quote:"+NormalizeTicker(ticker), func() (any, error) {
		code, err := p.searchInsCode(ctx, ticker)
		if err != nil {
			return Quote{}, err
		}
		body, err := p.client.GetClosingPriceInfo(ctx, code)
		if err != nil {
			return Quote{}, err
		}
		return parseClosingPriceInfo(body, p.loc)
	})
	if err != nil {
		return Quote{}, err
	}
	return result.(Quote), nil
}

func (p *Provider) priceFor(ctx context.Context, asset domain.Asset, quotes map[string]Quote, now time.Time) (domain.Price, error) {
	ticker, ok := asset.SourceID(Name)
	if !ok {
		return domain.Price{}, fmt.Errorf("%w: missing tsetmc identifier for %s", domain.ErrProviderFailure, asset.Symbol)
	}
	quote, ok := quotes[NormalizeTicker(ticker)]
	if !ok {
		var err error
		quote, err = p.fetchInstrumentQuote(ctx, ticker)
		if err != nil {
			return domain.Price{}, fmt.Errorf("%w: no quote for %s: %v", domain.ErrProviderFailure, ticker, err)
		}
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
