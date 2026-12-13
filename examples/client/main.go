package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

type quoteResponse struct {
	Data struct {
		Symbol    string `json:"symbol"`
		Price     *int64 `json:"price"`
		Scale     *int   `json:"scale"`
		Currency  string `json:"currency"`
		Unit      string `json:"unit"`
		Freshness string `json:"freshness"`
	} `json:"data"`
}

func main() {
	base := getenv("MARKET_DATA_URL", "http://localhost:8080")
	symbol := getenv("MARKET_DATA_SYMBOL", "usd")
	req, err := http.NewRequest(http.MethodGet, base+"/api/v1/prices/"+symbol, nil)
	if err != nil {
		panic(err)
	}
	if key := os.Getenv("MARKET_DATA_API_KEY"); key != "" {
		req.Header.Set("X-API-Key", key)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		fmt.Fprintf(os.Stderr, "request failed: %s\n%s\n", resp.Status, body)
		os.Exit(1)
	}

	var payload quoteResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		panic(err)
	}
	fmt.Printf("%s price=%v scale=%v %s/%s freshness=%s\n",
		payload.Data.Symbol, payload.Data.Price, payload.Data.Scale,
		payload.Data.Currency, payload.Data.Unit, payload.Data.Freshness)
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
