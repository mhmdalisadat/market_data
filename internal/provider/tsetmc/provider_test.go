package tsetmc

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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
