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
