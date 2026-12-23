package application

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"

	"github.com/avent/market-data/internal/cache"
	"github.com/avent/market-data/internal/domain"
	"github.com/avent/market-data/internal/observability"
	"github.com/avent/market-data/internal/provider"
	"github.com/avent/market-data/internal/registry"
)

type Service struct {
	registry *registry.Registry
	provider provider.Provider
	cache    *cache.TTLCache
	ttl      time.Duration
	maxStale time.Duration
	metrics  *observability.Metrics
	log      *slog.Logger
	now      func() time.Time
	group    singleflight.Group

	historyMu sync.Mutex
	history   map[string]historyEntry

	inflationMu sync.Mutex
	inflation   domain.InflationSeries
	inflationAt time.Time
	cpi         InflationSource
	cpiFallback InflationSource
}

// InflationSource fetches an official CPI series independent of asset prices.
type InflationSource interface {
	CPI(ctx context.Context) (domain.InflationSeries, error)
}

func (s *Service) SetInflation(primary, fallback InflationSource) {
	s.cpi = primary
	s.cpiFallback = fallback
}

type historyEntry struct {
	bars      []domain.Bar
	expiresAt time.Time
}

func NewService(
	reg *registry.Registry,
	prov provider.Provider,
	c *cache.TTLCache,
	ttl time.Duration,
	maxStale time.Duration,
	metrics *observability.Metrics,
	log *slog.Logger,
) *Service {
	if log == nil {
		log = slog.Default()
	}
	return &Service{
		registry: reg,
		provider: prov,
		cache:    c,
		ttl:      ttl,
		maxStale: maxStale,
		metrics:  metrics,
		log:      log,
		now:      time.Now,
		history:  make(map[string]historyEntry),
	}
}

func (s *Service) SetNow(now func() time.Time) { s.now = now }

func (s *Service) ListAssets(category string) ([]domain.Asset, error) {
	if category != "" && !domain.Category(strings.ToLower(category)).Valid() {
		return nil, domain.ErrInvalidCategory
	}
	return s.registry.List(category), nil
}

func (s *Service) GetAsset(symbol string) (domain.Asset, error) {
	if err := validateSymbol(symbol); err != nil {
		return domain.Asset{}, err
	}
	return s.registry.Get(symbol)
}

func (s *Service) Categories() []domain.Category {
	return s.registry.Categories()
}

func (s *Service) GetHistory(ctx context.Context, symbol string, from, to time.Time) (domain.History, error) {
	asset, err := s.GetAsset(symbol)
	if err != nil {
		return domain.History{}, err
	}
	if from.IsZero() || to.IsZero() || from.After(to) {
		return domain.History{}, domain.ErrInvalidRange
	}
	bars, err := s.historyFor(ctx, asset)
	if err != nil {
		return domain.History{}, err
	}
	filtered := make([]domain.Bar, 0, len(bars))
	for _, bar := range bars {
		day := bar.Date.UTC()
		if day.Before(from) || day.After(to) {
			continue
		}
		filtered = append(filtered, bar)
	}
	if len(filtered) == 0 {
		return domain.History{}, domain.ErrHistoryUnavailable
	}
	providerName := ""
	if hp, ok := s.provider.(provider.HistoryProvider); ok {
		providerName = hp.Name()
	}
	if id, ok := asset.SourceID("tsetmc"); ok && id != "" {
		providerName = "tsetmc"
	} else if id, ok := asset.SourceID("tgju"); ok && id != "" {
		providerName = "tgju"
	} else if id, ok := asset.SourceID("yahoo"); ok && id != "" {
		providerName = "yahoo"
	}
	hist := domain.HistoryFromBars(asset, providerName, filtered, from, to)
	hist.FetchedAt = s.now().UTC().Format(time.RFC3339)
	return hist, nil
}

func (s *Service) GetInflation(ctx context.Context) (domain.InflationSeries, error) {
	s.inflationMu.Lock()
	if len(s.inflation.Points) > 0 && s.now().Before(s.inflationAt.Add(24*time.Hour)) {
		out := s.inflation
		s.inflationMu.Unlock()
		return out, nil
	}
	s.inflationMu.Unlock()

	var lastErr error
	for _, src := range []InflationSource{s.cpi, s.cpiFallback} {
		if src == nil {
			continue
		}
		series, err := src.CPI(ctx)
		if err != nil {
			lastErr = err
			s.log.Warn("inflation fetch failed", "err", err)
			continue
		}
		if len(series.Points) == 0 {
			lastErr = domain.ErrInflationUnavailable
			continue
		}
		s.inflationMu.Lock()
		s.inflation = series
		s.inflationAt = s.now()
		s.inflationMu.Unlock()
		return series, nil
	}
	if lastErr == nil {
		lastErr = domain.ErrInflationUnavailable
	}
	return domain.InflationSeries{}, lastErr
}

func (s *Service) historyFor(ctx context.Context, asset domain.Asset) ([]domain.Bar, error) {
	now := s.now()
	s.historyMu.Lock()
	if entry, ok := s.history[asset.Symbol]; ok && now.Before(entry.expiresAt) {
		bars := append([]domain.Bar(nil), entry.bars...)
		s.historyMu.Unlock()
		return bars, nil
	}
	s.historyMu.Unlock()

	hp, ok := s.provider.(provider.HistoryProvider)
	if !ok {
		return nil, domain.ErrHistoryUnavailable
	}
	v, err, _ := s.group.Do("history:"+asset.Symbol, func() (any, error) {
		return hp.History(ctx, asset)
	})
	if err != nil {
		return nil, err
	}
	bars := v.([]domain.Bar)
	s.historyMu.Lock()
	s.history[asset.Symbol] = historyEntry{bars: bars, expiresAt: now.Add(30 * time.Minute)}
	s.historyMu.Unlock()
	return append([]domain.Bar(nil), bars...), nil
}

func (s *Service) GetPrice(ctx context.Context, symbol string) (domain.Quote, error) {
	asset, err := s.GetAsset(symbol)
	if err != nil {
		return domain.Quote{}, err
	}
	return s.quoteFor(ctx, asset)
}

func (s *Service) ListPrices(ctx context.Context, category string, symbols []string) ([]domain.Quote, error) {
	assets, err := s.selectAssets(category, symbols)
	if err != nil {
		return nil, err
	}

	bySymbol := make(map[string]domain.Quote, len(assets))
	missing := make([]domain.Asset, 0)
	for _, asset := range assets {
		if quote, ok := s.quoteFromCache(asset); ok {
			bySymbol[asset.Symbol] = quote
			continue
		}
		if s.metrics != nil {
			s.metrics.CacheMiss()
		}
		missing = append(missing, asset)
	}

	if len(missing) > 0 {
		s.refreshBatch(ctx, missing)
	}

	out := make([]domain.Quote, 0, len(assets))
	for _, asset := range assets {
		if q, ok := bySymbol[asset.Symbol]; ok {
			out = append(out, q)
			continue
		}
		q, err := s.quoteFromCacheOrUnavailable(asset)
		if err != nil {
			return nil, err
		}
		out = append(out, q)
	}
	return out, nil
}

func (s *Service) quoteFor(ctx context.Context, asset domain.Asset) (domain.Quote, error) {
	if quote, ok := s.quoteFromCache(asset); ok {
		return quote, nil
	}
	if s.metrics != nil {
		s.metrics.CacheMiss()
	}

	_, err, _ := s.group.Do(asset.Symbol, func() (any, error) {
		return nil, s.refreshOne(ctx, asset)
	})
	if err != nil {
		s.log.Warn("provider refresh failed", "symbol", asset.Symbol, "err", err)
	}
	return s.quoteFromCacheOrUnavailable(asset)
}

// RefreshAll fetches every registered asset. The background poller calls this
// on startup and then on each refresh interval. API requests serve the cache.
func (s *Service) RefreshAll(ctx context.Context) {
	assets := s.registry.List("")
	if len(assets) == 0 {
		return
	}
	started := s.now()
	s.log.Info("price refresh started", "symbols", len(assets))
	s.refreshBatch(ctx, assets)
	s.log.Info("price refresh finished", "symbols", len(assets), "duration", s.now().Sub(started).String())
}

// RunRefreshLoop refreshes prices immediately, then every interval, until ctx is cancelled.
func (s *Service) RunRefreshLoop(ctx context.Context, interval, timeout time.Duration) {
	s.refreshOnce(ctx, timeout)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.refreshOnce(ctx, timeout)
		}
	}
}

func (s *Service) refreshOnce(parent context.Context, timeout time.Duration) {
	if parent.Err() != nil {
		return
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	s.RefreshAll(ctx)
}

func (s *Service) refreshBatch(ctx context.Context, assets []domain.Asset) {
	if err := ctx.Err(); err != nil {
		s.log.Warn("price refresh skipped", "err", err)
		return
	}
	if batch, ok := s.provider.(provider.BatchProvider); ok {
		prices, err := batch.FetchBatch(ctx, assets)
		if err != nil {
			s.log.Warn("batch provider refresh failed", "err", err)
		}
		for _, asset := range assets {
			if price, ok := prices[asset.Symbol]; ok {
				s.store(asset.Symbol, price)
			}
		}
		return
	}
	for _, asset := range assets {
		if err := s.refreshOne(ctx, asset); err != nil {
			s.log.Warn("provider refresh failed", "symbol", asset.Symbol, "err", err)
		}
	}
}

func (s *Service) refreshOne(ctx context.Context, asset domain.Asset) error {
	price, err := s.provider.Fetch(ctx, asset)
	if err != nil {
		return err
	}
	s.store(asset.Symbol, price)
	return nil
}

func (s *Service) store(symbol string, price domain.Price) {
	now := s.now().UTC()
	price.IngestedAt = now
	price.UpdatedAt = now
	price.Status = domain.StatusOK
	s.cache.Set(symbol, price)
	if s.metrics != nil {
		s.metrics.SetLastRefresh(symbol, now)
	}
}

func (s *Service) quoteFromCache(asset domain.Asset) (domain.Quote, bool) {
	price, ok, fresh := s.cache.Get(asset.Symbol)
	if !ok {
		return domain.Quote{}, false
	}
	if fresh {
		if s.metrics != nil {
			s.metrics.CacheHit()
		}
		return domain.QuoteFromPrice(asset, price, domain.FreshnessFresh), true
	}
	if s.metrics != nil {
		s.metrics.CacheMiss()
	}
	freshness := domain.ClassifyFreshness(price.UpdatedAt, s.now(), s.ttl, s.maxStale)
	if freshness == domain.FreshnessUnavailable {
		return domain.UnavailableQuote(asset), true
	}
	return domain.QuoteFromPrice(asset, price, freshness), true
}

func (s *Service) quoteFromCacheOrUnavailable(asset domain.Asset) (domain.Quote, error) {
	price, ok, _ := s.cache.Get(asset.Symbol)
	if !ok {
		return domain.UnavailableQuote(asset), nil
	}
	freshness := domain.ClassifyFreshness(price.UpdatedAt, s.now(), s.ttl, s.maxStale)
	if freshness == domain.FreshnessUnavailable {
		return domain.UnavailableQuote(asset), nil
	}
	return domain.QuoteFromPrice(asset, price, freshness), nil
}

func (s *Service) selectAssets(category string, symbols []string) ([]domain.Asset, error) {
	if len(symbols) == 0 {
		return s.ListAssets(category)
	}
	out := make([]domain.Asset, 0, len(symbols))
	seen := map[string]struct{}{}
	for _, symbol := range symbols {
		if err := validateSymbol(symbol); err != nil {
			return nil, err
		}
		asset, err := s.registry.Get(symbol)
		if err != nil {
			return nil, err
		}
		if category != "" && string(asset.Category) != strings.ToLower(category) {
			continue
		}
		if _, ok := seen[asset.Symbol]; ok {
			continue
		}
		seen[asset.Symbol] = struct{}{}
		out = append(out, asset)
	}
	return out, nil
}

func validateSymbol(symbol string) error {
	s := domain.NormalizeSymbol(symbol)
	if s == "" || len(s) > 64 {
		return domain.ErrInvalidSymbol
	}
	for _, r := range s {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '_' && r != '-' && r != '.' {
			return domain.ErrInvalidSymbol
		}
	}
	return nil
}

func (s *Service) Ready() error {
	if s.registry == nil || s.registry.Len() == 0 {
		return fmt.Errorf("registry not ready")
	}
	if s.provider == nil {
		return fmt.Errorf("provider not ready")
	}
	return nil
}
