package application

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/avent/market-data/internal/cache"
	"github.com/avent/market-data/internal/domain"
	"github.com/avent/market-data/internal/registry"
)

type fakeProvider struct {
	mu     sync.Mutex
	calls  atomic.Int32
	fail   bool
	delay  time.Duration
	prices map[string]domain.Price
}

func (f *fakeProvider) Name() string { return "fake" }

func (f *fakeProvider) Fetch(ctx context.Context, asset domain.Asset) (domain.Price, error) {
	f.calls.Add(1)
	if f.delay > 0 {
		select {
		case <-ctx.Done():
			return domain.Price{}, ctx.Err()
		case <-time.After(f.delay):
		}
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail {
		return domain.Price{}, errors.New("upstream down")
	}
	p, ok := f.prices[asset.Symbol]
	if !ok {
		return domain.Price{}, errors.New("missing fake price")
	}
	now := time.Now().UTC()
	p.FetchedAt = now
	p.IngestedAt = now
	p.UpdatedAt = now
	p.Status = domain.StatusOK
	p.Provider = "fake"
	return p, nil
}

func (f *fakeProvider) FetchBatch(ctx context.Context, assets []domain.Asset) (map[string]domain.Price, error) {
	out := map[string]domain.Price{}
	for _, asset := range assets {
		p, err := f.Fetch(ctx, asset)
		if err != nil {
			continue
		}
		out[asset.Symbol] = p
	}
	return out, nil
}

func testService(t *testing.T, prov *fakeProvider, ttl time.Duration) *Service {
	t.Helper()
	reg, err := registry.New(registry.DefaultAssets())
	if err != nil {
		t.Fatal(err)
	}
	return NewService(reg, prov, cache.NewTTL(ttl), ttl, 15*time.Minute, nil, nil)
}

func samplePrices() map[string]domain.Price {
	return map[string]domain.Price{
		"gold_18k":     {Symbol: "gold_18k", Value: 256007000, Scale: 0, Currency: "IRR", Unit: "gram"},
		"usd":          {Symbol: "usd", Value: 2877500, Scale: 0, Currency: "IRR", Unit: "banknote"},
		"btc":          {Symbol: "btc", Value: 4775335, Scale: 2, Currency: "USD", Unit: "coin"},
		"silver_999":   {Symbol: "silver_999", Value: 4332000, Scale: 0, Currency: "IRR", Unit: "gram"},
		"copper":       {Symbol: "copper", Value: 5389, Scale: 3, Currency: "USD", Unit: "pound"},
		"tse_index":    {Symbol: "tse_index", Value: 991798158, Scale: 2, Currency: "IRR", Unit: "point"},
		"gold_24k":     {Symbol: "gold_24k", Value: 341339000, Scale: 0, Currency: "IRR", Unit: "gram"},
		"gold_ounce":   {Symbol: "gold_ounce", Value: 372594, Scale: 2, Currency: "USD", Unit: "ounce"},
		"silver_ounce": {Symbol: "silver_ounce", Value: 4378, Scale: 2, Currency: "USD", Unit: "ounce"},
	}
}

func TestGetPriceFreshThenCached(t *testing.T) {
	prov := &fakeProvider{prices: samplePrices()}
	svc := testService(t, prov, time.Minute)
	q, err := svc.GetPrice(context.Background(), "usd")
	if err != nil {
		t.Fatal(err)
	}
	if q.Freshness != domain.FreshnessFresh || q.Price == nil || q.Price.String() != "2877500" {
		t.Fatalf("unexpected quote: %+v", q)
	}
	_, _ = svc.GetPrice(context.Background(), "usd")
	if prov.calls.Load() != 1 {
		t.Fatalf("expected one provider call, got %d", prov.calls.Load())
	}
}

func TestStalePriceWhenProviderFails(t *testing.T) {
	prov := &fakeProvider{prices: samplePrices()}
	svc := testService(t, prov, 20*time.Millisecond)
	if _, err := svc.GetPrice(context.Background(), "btc"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(30 * time.Millisecond)
	prov.fail = true
	q, err := svc.GetPrice(context.Background(), "btc")
	if err != nil {
		t.Fatal(err)
	}
	if q.Freshness != domain.FreshnessStale {
		t.Fatalf("expected stale, got %s", q.Freshness)
	}
	if q.Price == nil {
		t.Fatal("expected last known price")
	}
}

func TestUnavailableWhenNoSuccessfulPrice(t *testing.T) {
	prov := &fakeProvider{fail: true, prices: samplePrices()}
	svc := testService(t, prov, time.Minute)
	q, err := svc.GetPrice(context.Background(), "copper")
	if err != nil {
		t.Fatal(err)
	}
	if q.Freshness != domain.FreshnessUnavailable || q.Price != nil {
		t.Fatalf("expected unavailable, got %+v", q)
	}
}

func TestUnknownAndInvalidAssets(t *testing.T) {
	svc := testService(t, &fakeProvider{prices: samplePrices()}, time.Minute)
	if _, err := svc.GetPrice(context.Background(), "nope"); !errors.Is(err, domain.ErrAssetNotFound) {
		t.Fatalf("got %v", err)
	}
	if _, err := svc.GetPrice(context.Background(), "../x"); !errors.Is(err, domain.ErrInvalidSymbol) {
		t.Fatalf("got %v", err)
	}
}

func TestBatchAndCategoryFilter(t *testing.T) {
	prov := &fakeProvider{prices: samplePrices()}
	svc := testService(t, prov, time.Minute)
	quotes, err := svc.ListPrices(context.Background(), "gold", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(quotes) != 3 {
		t.Fatalf("got %d gold quotes", len(quotes))
	}
	batch, err := svc.ListPrices(context.Background(), "", []string{"usd", "btc", "tse_index"})
	if err != nil {
		t.Fatal(err)
	}
	if len(batch) != 3 {
		t.Fatalf("got %d batch quotes", len(batch))
	}
}

func TestConcurrentFetchesAreCoalesced(t *testing.T) {
	prov := &fakeProvider{prices: samplePrices(), delay: 40 * time.Millisecond}
	svc := testService(t, prov, time.Minute)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := svc.GetPrice(context.Background(), "gold_18k"); err != nil {
				t.Errorf("get price: %v", err)
			}
		}()
	}
	wg.Wait()
	if prov.calls.Load() != 1 {
		t.Fatalf("expected coalesced fetch, got %d calls", prov.calls.Load())
	}
}

func TestScheduledRefreshServesCache(t *testing.T) {
	prov := &fakeProvider{prices: samplePrices()}
	svc := testService(t, prov, time.Minute)
	svc.RefreshAll(context.Background())
	calls := prov.calls.Load()
	if calls != int32(len(registry.DefaultAssets())) {
		t.Fatalf("refresh calls = %d", calls)
	}
	q, err := svc.GetPrice(context.Background(), "usd")
	if err != nil {
		t.Fatal(err)
	}
	if q.Freshness != domain.FreshnessFresh || q.Price == nil {
		t.Fatalf("unexpected quote %+v", q)
	}
	if prov.calls.Load() != calls {
		t.Fatal("api request fetched from the provider")
	}
}

func TestStaleCacheDoesNotRefetch(t *testing.T) {
	prov := &fakeProvider{prices: samplePrices()}
	svc := testService(t, prov, 20*time.Millisecond)
	if _, err := svc.GetPrice(context.Background(), "usd"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(30 * time.Millisecond)
	calls := prov.calls.Load()
	q, err := svc.GetPrice(context.Background(), "usd")
	if err != nil {
		t.Fatal(err)
	}
	if q.Freshness != domain.FreshnessStale {
		t.Fatalf("expected stale, got %s", q.Freshness)
	}
	if prov.calls.Load() != calls {
		t.Fatal("stale request fetched from the provider")
	}
}

type stubCPI struct {
	series domain.InflationSeries
	err    error
}

func (s stubCPI) CPI(context.Context) (domain.InflationSeries, error) {
	return s.series, s.err
}

func TestGetInflationUsesPrimaryThenFallback(t *testing.T) {
	prov := &fakeProvider{prices: samplePrices()}
	svc := testService(t, prov, time.Minute)
	svc.SetInflation(
		stubCPI{err: domain.ErrInflationUnavailable},
		stubCPI{series: domain.InflationSeries{
			ID: "cpi_ir_wb_annual", Frequency: "annual",
			Points: []domain.InflationPoint{{Date: "2025-01-01", Year: 2025, Index: 4030}},
		}},
	)
	got, err := svc.GetInflation(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "cpi_ir_wb_annual" || len(got.Points) != 1 {
		t.Fatalf("fallback %+v", got)
	}
}

func TestRefreshLoopStopsWhenCancelled(t *testing.T) {
	prov := &fakeProvider{prices: samplePrices()}
	svc := testService(t, prov, time.Minute)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	done := make(chan struct{})
	go func() {
		svc.RunRefreshLoop(ctx, time.Hour, time.Second)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("refresh loop did not stop")
	}
	if prov.calls.Load() != 0 {
		t.Fatalf("cancelled loop fetched %d times", prov.calls.Load())
	}
}
