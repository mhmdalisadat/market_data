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
)

func TestClientFetchesMarketWatchAndRetries(t *testing.T) {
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
		if hits.Add(1) == 1 {
			http.Error(w, "busy", http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	client, err := NewClient(ClientConfig{
		BaseURL:    srv.URL,
		Timeout:    2 * time.Second,
		MaxRetries: 3,
		Backoff:    10 * time.Millisecond,
		HTTPClient: srv.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := client.GetMarketWatch(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) == 0 {
		t.Fatal("empty body")
	}
	if hits.Load() < 2 {
		t.Fatalf("expected retry, hits=%d", hits.Load())
	}
}

func TestClientHonorsContextCancel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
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
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := client.GetMarketWatch(ctx); err == nil {
		t.Fatal("expected context error")
	}
}

func TestInstrumentSearchURLEncodesPersianOnce(t *testing.T) {
	client, err := NewClient(ClientConfig{BaseURL: "https://cdn.tsetmc.com", MaxRetries: 1})
	if err != nil {
		t.Fatal(err)
	}
	got, err := client.InstrumentSearchURL("پیزد")
	if err != nil {
		t.Fatal(err)
	}
	want := "https://cdn.tsetmc.com/api/Instrument/GetInstrumentSearch/%D9%BE%DB%8C%D8%B2%D8%AF"
	if got != want {
		t.Fatalf("got %s want %s", got, want)
	}
}

func TestClientDailyHistoryFallsBackToLimitedDepth(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		switch r.URL.Path {
		case "/api/ClosingPrice/GetClosingPriceDailyList/123/0":
			http.Error(w, "boom", http.StatusInternalServerError)
		case "/api/ClosingPrice/GetClosingPriceDailyList/123/400":
			_, _ = w.Write([]byte(`{"closingPriceDaily":[{"dEven":20261216,"pClosing":10,"zTotTran":1,"qTotTran5J":1}]}`))
		default:
			http.NotFound(w, r)
		}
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
	body, err := client.GetDailyHistory(context.Background(), "123")
	if err != nil {
		t.Fatal(err)
	}
	if len(body) == 0 {
		t.Fatal("empty fallback body")
	}
	if hits.Load() < 2 {
		t.Fatalf("expected full then fallback request, hits=%d", hits.Load())
	}
}
