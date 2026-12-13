package tgju

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/avent/market-data/internal/domain"
	"github.com/avent/market-data/internal/registry"
)

func TestProviderFetchFromFixtureServer(t *testing.T) {
	html, err := os.ReadFile(filepath.Join("..", "..", "..", "tests", "fixtures", "tgju", "profile_price_dollar_rl.html"))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/profile/price_dollar_rl" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(html)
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
	var asset domain.Asset
	for _, item := range registry.DefaultAssets() {
		if item.Symbol == "usd" {
			asset = item
			break
		}
	}
	if asset.Symbol != "usd" {
		t.Fatal("usd asset missing from registry")
	}
	price, err := p.Fetch(context.Background(), asset)
	if err != nil {
		t.Fatal(err)
	}
	if price.Value != 2877500 || price.Currency != "IRR" || price.Provider != "tgju" {
		t.Fatalf("unexpected price %+v", price)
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
		Symbol:    "usd",
		SourceIDs: map[string]string{"tgju": "price_dollar_rl"},
		Currency:  "IRR",
		Unit:      "banknote",
	})
	if err == nil {
		t.Fatal("expected provider failure")
	}
}
