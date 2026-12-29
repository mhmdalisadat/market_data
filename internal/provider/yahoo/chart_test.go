package yahoo

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseQuoteAndHistoryFixture(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "tests", "fixtures", "yahoo", "chart_gspc.json"))
	if err != nil {
		t.Fatal(err)
	}
	quote, err := ParseQuote(body)
	if err != nil {
		t.Fatal(err)
	}
	if quote.Value != 693601 || quote.Scale != 2 || quote.Currency != "USD" {
		t.Fatalf("unexpected quote %+v", quote)
	}
	bars, err := ParseHistory(body)
	if err != nil {
		t.Fatal(err)
	}
	if len(bars) != 3 {
		t.Fatalf("bars %d", len(bars))
	}
	if bars[2].Close != 693601 || bars[2].Scale != 2 {
		t.Fatalf("last bar %+v", bars[2])
	}
}

func TestParseHistoryAdjustsOHLCAndPreservesRawClose(t *testing.T) {
	body := []byte(`{"chart":{"result":[{"meta":{"currency":"USD","exchangeTimezoneName":"America/New_York"},"timestamp":[1734627600],"indicators":{"quote":[{"open":[100],"high":[110],"low":[90],"close":[100],"volume":[42]}],"adjclose":[{"adjclose":[50]}]}}],"error":null}}`)
	bars, err := ParseHistory(body)
	if err != nil {
		t.Fatal(err)
	}
	if len(bars) != 1 {
		t.Fatalf("bars %d", len(bars))
	}
	bar := bars[0]
	if bar.Open != 5000 || bar.High != 5500 || bar.Low != 4500 || bar.Close != 5000 || bar.CloseRaw != 10000 {
		t.Fatalf("unexpected adjusted bar %+v", bar)
	}
	if got := bar.Date.Format("2006-01-02"); got != "2024-12-19" {
		t.Fatalf("unexpected exchange date %s", got)
	}
}
