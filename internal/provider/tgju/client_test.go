package tgju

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

func TestClientFetchesProfileAndRetries(t *testing.T) {
	html, err := os.ReadFile(filepath.Join("..", "..", "..", "tests", "fixtures", "tgju", "profile_geram18.html"))
	if err != nil {
		t.Fatal(err)
	}
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/profile/geram18" {
			http.NotFound(w, r)
			return
		}
		if hits.Add(1) == 1 {
			http.Error(w, "busy", http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(html)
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
	body, err := client.GetProfile(context.Background(), "geram18")
	if err != nil {
		t.Fatal(err)
	}
	if len(body) == 0 {
		t.Fatal("empty body")
	}
	if hits.Load() < 2 {
		t.Fatalf("expected retry, hits=%d", hits.Load())
	}
}

func TestClientRejectsUnsafeProfileID(t *testing.T) {
	client, err := NewClient(ClientConfig{BaseURL: "https://www.tgju.org", Timeout: time.Second, MaxRetries: 1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.ProfileURL("../etc/passwd"); err == nil {
		t.Fatal("expected invalid identifier")
	}
	if _, err := client.ProfileURL("geram18"); err != nil {
		t.Fatal(err)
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
	if _, err := client.GetProfile(ctx, "geram18"); err == nil {
		t.Fatal("expected context error")
	}
}
