package tgju

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseHistoryFixture(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "tests", "fixtures", "tgju", "history_crypto-bitcoin.json"))
	if err != nil {
		t.Fatal(err)
	}
	bars, err := ParseHistory(body)
	if err != nil {
		t.Fatal(err)
	}
	if len(bars) != 3 {
		t.Fatalf("bars %d", len(bars))
	}
	if bars[0].Date.Format("2006-01-02") != "2026-12-11" || bars[2].Close != 10510 || bars[2].Scale != 2 {
		t.Fatalf("unexpected bars %+v", bars)
	}
}
