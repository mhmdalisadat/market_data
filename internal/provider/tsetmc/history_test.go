package tsetmc

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseDailyHistoryFixture(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "tests", "fixtures", "tsetmc", "daily_femeli.json"))
	if err != nil {
		t.Fatal(err)
	}
	bars, err := ParseDailyHistory(body)
	if err != nil {
		t.Fatal(err)
	}
	if len(bars) != 2 {
		t.Fatalf("bars %d", len(bars))
	}
	if bars[0].Date.Format("2006-01-02") != "2026-12-12" || bars[1].Close != 28990 {
		t.Fatalf("unexpected bars %+v", bars)
	}
}

func TestParseInsCodesFromMarketWatch(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "tests", "fixtures", "tsetmc", "marketwatch.json"))
	if err != nil {
		t.Fatal(err)
	}
	codes, err := ParseInsCodes(body)
	if err != nil {
		t.Fatal(err)
	}
	if codes[NormalizeTicker("فملی")] == "" || codes[NormalizeTicker("خودرو")] == "" {
		t.Fatalf("missing ins codes: %+v", codes)
	}
}
