package httptransport

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/avent/market-data/internal/application"
	"github.com/avent/market-data/internal/cache"
	"github.com/avent/market-data/internal/domain"
	"github.com/avent/market-data/internal/registry"
)

type stubProvider struct {
	fail bool
}

func (s stubProvider) Name() string { return "stub" }

func (s stubProvider) History(_ context.Context, asset domain.Asset) ([]domain.Bar, error) {
	if s.fail {
		return nil, domain.ErrProviderFailure
	}
	return []domain.Bar{
		{Date: time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC), Open: 900, High: 1100, Low: 800, Close: 1000, Scale: 0},
		{Date: time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC), Open: 1000, High: 1200, Low: 950, Close: 1100, Scale: 0},
	}, nil
}

func (s stubProvider) Fetch(_ context.Context, asset domain.Asset) (domain.Price, error) {
	if s.fail {
		return domain.Price{}, domain.ErrProviderFailure
	}
	now := time.Now().UTC()
	return domain.Price{
		Symbol:     asset.Symbol,
		Value:      1000,
		Scale:      0,
		Currency:   asset.Currency,
		Unit:       asset.Unit,
		Provider:   "stub",
		FetchedAt:  now,
		IngestedAt: now,
		UpdatedAt:  now,
		Status:     domain.StatusOK,
	}, nil
}

func testHandler(t *testing.T, fail bool, keys []string) http.Handler {
	t.Helper()
	reg, err := registry.New(registry.DefaultAssets())
	if err != nil {
		t.Fatal(err)
	}
	svc := application.NewService(reg, stubProvider{fail: fail}, cache.NewTTL(time.Minute), time.Minute, 15*time.Minute, nil, nil)
	mw := NewMiddleware(keys, 1<<20, 100, 100, nil, slogDiscard())
	return NewServer(svc, mw, nil, nil, slogDiscard()).Handler()
}

func TestHealthReadyAndAssets(t *testing.T) {
	h := testHandler(t, false, nil)

	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("health %d", rr.Code)
	}

	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/ready", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("ready %d", rr.Code)
	}

	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/v1/assets?category=gold", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("assets %d %s", rr.Code, rr.Body.String())
	}

	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/v1/assets?category=stock", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("stock assets %d %s", rr.Code, rr.Body.String())
	}
}

func TestPriceEndpointsAndErrors(t *testing.T) {
	h := testHandler(t, false, nil)

	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/v1/prices/usd", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("price %d %s", rr.Code, rr.Body.String())
	}
	var payload itemResponse[domain.Quote]
	if err := json.Unmarshal(rr.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Data.Freshness != domain.FreshnessFresh || payload.Data.Symbol != "usd" {
		t.Fatalf("unexpected payload %+v", payload.Data)
	}
	if payload.Data.Price == nil || payload.Data.Price.String() != "1000" {
		t.Fatalf("expected divided price, got %+v", payload.Data.Price)
	}
	if strings.Contains(rr.Body.String(), `"scale"`) {
		t.Fatalf("scale leaked into response: %s", rr.Body.String())
	}

	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/v1/prices?symbols=usd,btc,tse_index", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("batch %d %s", rr.Code, rr.Body.String())
	}

	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/v1/history/btc?from=2026-12-12&to=2026-12-13", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("history %d %s", rr.Code, rr.Body.String())
	}
	var history itemResponse[domain.History]
	if err := json.Unmarshal(rr.Body.Bytes(), &history); err != nil {
		t.Fatal(err)
	}
	if history.Data.Symbol != "btc" || len(history.Data.Bars) != 2 || history.Data.Bars[1].Close != "1100" {
		t.Fatalf("unexpected history %+v", history.Data)
	}
	if history.Data.PriceType != "close" || !history.Data.Tradable {
		t.Fatalf("history metadata %+v", history.Data)
	}

	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/v1/inflation", nil))
	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("inflation without source %d %s", rr.Code, rr.Body.String())
	}

	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/v1/prices/unknown", nil))
	if rr.Code != http.StatusNotFound {
		t.Fatalf("unknown %d", rr.Code)
	}

	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/v1/assets?category=nope", nil))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("bad category %d", rr.Code)
	}
}

func TestUSSharePriceWithClassTicker(t *testing.T) {
	h := testHandler(t, false, nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/v1/prices/BRK.B", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("Berkshire price: %d %s", rr.Code, rr.Body.String())
	}
	var response itemResponse[domain.Quote]
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	quote := response.Data
	if quote.Symbol != "brk.b" || quote.Ticker != "BRK.B" || quote.Currency != "USD" || quote.Unit != "share" || quote.Market != "us" || quote.Sector != "financials" {
		t.Fatalf("unexpected Berkshire quote: %+v", quote)
	}
}

func TestUnavailablePriceStatus(t *testing.T) {
	h := testHandler(t, true, nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/v1/prices/copper", nil))
	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("got %d %s", rr.Code, rr.Body.String())
	}
}

func TestAPIKeyAuth(t *testing.T) {
	h := testHandler(t, false, []string{"secret"})
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/v1/assets", nil))
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("got %d", rr.Code)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/assets", nil)
	req.Header.Set("X-API-Key", "secret")
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("authed %d %s", rr.Code, rr.Body.String())
	}

	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("health should stay public")
	}

	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("metrics %d", rr.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/prices/usd", nil)
	req.Header.Set("Authorization", "Bearer secret")
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("bearer %d %s", rr.Code, rr.Body.String())
	}
}

func TestDorjFeed(t *testing.T) {
	h := testHandler(t, false, []string{"secret"})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/feeds/silver_ounce", nil)
	req.Header.Set("X-API-Key", "secret")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("feed %d %s", rr.Code, rr.Body.String())
	}
	var feed struct {
		Value      string `json:"value"`
		ObservedAt string `json:"observed_at"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &feed); err != nil {
		t.Fatal(err)
	}
	if feed.Value != "1000" || feed.ObservedAt == "" {
		t.Fatalf("unexpected feed %+v", feed)
	}

	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/v1/feeds/usd?api_key=secret", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("query key %d %s", rr.Code, rr.Body.String())
	}
}
