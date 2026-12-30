package yahoo

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/avent/market-data/internal/domain"
)

func TestProviderFetchAndHistory(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "tests", "fixtures", "yahoo", "chart_gspc.json"))
	if err != nil {
		t.Fatal(err)
	}
	var ranges []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/v8/finance/chart/") {
			http.NotFound(w, r)
			return
		}
		ranges = append(ranges, r.URL.Query().Get("range"))
		_, _ = w.Write(body)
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
	asset := domain.Asset{
		Symbol:    "sp500",
		SourceIDs: map[string]string{Name: "^GSPC"},
		Currency:  "USD",
		Unit:      "point",
	}
	price, err := p.Fetch(context.Background(), asset)
	if err != nil {
		t.Fatal(err)
	}
	if price.Value != 693601 || price.Scale != 2 || price.Provider != Name {
		t.Fatalf("price %+v", price)
	}
	bars, err := p.History(context.Background(), asset)
	if err != nil {
		t.Fatal(err)
	}
	if len(bars) != 3 {
		t.Fatalf("bars %d", len(bars))
	}
	if got := ranges[len(ranges)-1]; got != "" {
		t.Fatalf("history did not use period1/period2 first; range=%q requests=%v", got, ranges)
	}
}

func TestChartURLAllowsIndexCaret(t *testing.T) {
	client, err := NewClient(ClientConfig{BaseURL: "https://query1.finance.yahoo.com", MaxRetries: 1})
	if err != nil {
		t.Fatal(err)
	}
	got, err := client.ChartURL("^GSPC", "1y")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "/v8/finance/chart/%5EGSPC") && !strings.Contains(got, "/v8/finance/chart/^GSPC") {
		t.Fatalf("unexpected url %s", got)
	}
	if !strings.Contains(got, "range=1y") {
		t.Fatalf("missing range: %s", got)
	}
}
