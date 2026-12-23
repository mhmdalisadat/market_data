package tsetmc

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/avent/market-data/internal/domain"
	"github.com/avent/market-data/internal/registry"
)

func TestProviderFetchBatchFromFixtureServer(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "tests", "fixtures", "tsetmc", "marketwatch.json"))
	if err != nil {
		t.Fatal(err)
	}
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/ClosingPrice/GetMarketWatch" {
			http.NotFound(w, r)
			return
		}
		hits.Add(1)
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	client, err := NewClient(ClientConfig{
		BaseURL:    srv.URL,
		Timeout:    2 * time.Second,
		MaxRetries: 1,
		HTTPClient: srv.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	p := NewProvider(client, nil)

	var stocks []domain.Asset
	for _, item := range registry.DefaultAssets() {
		if item.Category == domain.CategoryStock {
			stocks = append(stocks, item)
		}
	}
	if len(stocks) == 0 {
		t.Fatal("stock assets missing from registry")
	}

	prices, err := p.FetchBatch(context.Background(), stocks)
	if err != nil {
		t.Fatal(err)
	}
	if hits.Load() != 1 {
		t.Fatalf("expected one market watch request, got %d", hits.Load())
	}
	khodro, ok := prices["khodro"]
	if !ok || khodro.Value != 1017 || khodro.Currency != "IRR" || khodro.Unit != "share" || khodro.Provider != Name {
		t.Fatalf("unexpected khodro %+v ok=%v", khodro, ok)
	}
	if prices["foolad"].Value != 5810 {
		t.Fatalf("foolad %+v", prices["foolad"])
	}
	if prices["femeli"].Value != 28130 {
		t.Fatalf("femeli %+v", prices["femeli"])
	}
}

func TestQuoteMissingFromMarketWatchUsesClosingPriceInfo(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/ClosingPrice/GetMarketWatch":
			_, _ = w.Write([]byte(`{"marketwatch":[{"lva":"خودرو","pdv":1017}]}`))
		case "/api/Instrument/GetInstrumentSearch/زاگرس":
			_, _ = w.Write([]byte(`{"instrumentSearch":[{"lVal18AFC":"زاگرس","insCode":"13235547361447092","flow":2}]}`))
		case "/api/ClosingPrice/GetClosingPriceInfo/13235547361447092":
			_, _ = w.Write([]byte(`{"closingPriceInfo":{"dEven":20261221,"hEven":120100,"pDrCotVal":23900,"pClosing":23800}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	client, err := NewClient(ClientConfig{BaseURL: srv.URL, HTTPClient: srv.Client()})
	if err != nil {
		t.Fatal(err)
	}
	p := NewProvider(client, nil)
	price, err := p.Fetch(context.Background(), domain.Asset{
		Symbol:    "zagros",
		SourceIDs: map[string]string{Name: "زاگرس"},
		Currency:  "IRR",
		Unit:      "share",
	})
	if err != nil {
		t.Fatal(err)
	}
	wantTime := time.Date(2026, 12, 21, 12, 1, 0, 0, p.loc)
	if price.Value != 23900 || !price.SourceUpdatedAt.Equal(wantTime) {
		t.Fatalf("unexpected TSETMC quote: %+v", price)
	}
}

func TestProviderFailureDoesNotInventPrice(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusBadGateway)
	}))
	defer srv.Close()
	client, err := NewClient(ClientConfig{
		BaseURL:    srv.URL,
		Timeout:    time.Second,
		MaxRetries: 1,
		HTTPClient: srv.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	p := NewProvider(client, nil)
	_, err = p.Fetch(context.Background(), domain.Asset{
		Symbol:    "khodro",
		SourceIDs: map[string]string{"tsetmc": "خودرو"},
		Currency:  "IRR",
		Unit:      "share",
	})
	if err == nil {
		t.Fatal("expected provider failure")
	}
}

func TestProviderHistoryFallsBackToInstrumentSearch(t *testing.T) {
	watch, err := os.ReadFile(filepath.Join("..", "..", "..", "tests", "fixtures", "tsetmc", "marketwatch.json"))
	if err != nil {
		t.Fatal(err)
	}
	search, err := os.ReadFile(filepath.Join("..", "..", "..", "tests", "fixtures", "tsetmc", "instrument_search_pyazd.json"))
	if err != nil {
		t.Fatal(err)
	}
	daily, err := os.ReadFile(filepath.Join("..", "..", "..", "tests", "fixtures", "tsetmc", "daily_femeli.json"))
	if err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/ClosingPrice/GetMarketWatch":
			_, _ = w.Write(watch)
		case strings.HasPrefix(r.URL.Path, "/api/Instrument/GetInstrumentSearch/"):
			_, _ = w.Write(search)
		case strings.Contains(r.URL.Path, "/api/ClosingPrice/GetClosingPriceDailyList/32784604551756178/"):
			_, _ = w.Write(daily)
		case strings.Contains(r.URL.Path, "/api/ClosingPrice/GetClosingPriceDailyList/"):
			// Stale listings: older last day so freshest picker keeps the active code.
			_, _ = w.Write([]byte(`{"closingPriceDaily":[{"dEven":20100101,"pClosing":1000,"priceYesterday":1000,"zTotTran":1,"qTotTran5J":1}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client, err := NewClient(ClientConfig{
		BaseURL:    srv.URL,
		Timeout:    2 * time.Second,
		MaxRetries: 1,
		HTTPClient: srv.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	p := NewProvider(client, nil)
	bars, err := p.History(context.Background(), domain.Asset{
		Symbol:    "pyazd",
		SourceIDs: map[string]string{"tsetmc": "پیزد"},
		Currency:  "IRR",
		Unit:      "share",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(bars) == 0 {
		t.Fatal("expected history bars")
	}
}
