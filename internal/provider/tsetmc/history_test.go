package tsetmc

import (
	"math"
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
	// No capital gap: next priceYesterday equals today pClosing, so adj close stays raw.
	if bars[0].Date.Format("2006-01-02") != "2026-12-12" || bars[0].Close != 28260 {
		t.Fatalf("unexpected first bar %+v", bars[0])
	}
	if bars[1].Close != 28990 {
		t.Fatalf("unexpected last bar %+v", bars[1])
	}
	if bars[0].CloseRaw != 28260 || bars[1].CloseRaw != 28990 {
		t.Fatalf("raw close missing: %+v", bars)
	}
}

func TestParseDailyHistoryAppliesAdjustedClosing(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "tests", "fixtures", "tsetmc", "daily_adjust.json"))
	if err != nil {
		t.Fatal(err)
	}
	bars, err := ParseDailyHistory(body)
	if err != nil {
		t.Fatal(err)
	}
	if len(bars) != 3 {
		t.Fatalf("bars %d", len(bars))
	}
	// Gap: 2026-07-20 final 1118 → next priceYesterday 1072 → coef 1072/1118.
	// Latest day stays raw; earlier days are scaled like finpy-tse Adj Final.
	coef := 1072.0 / 1118.0
	wantMid := int64(math.Round(1118 * coef)) // 1072
	wantOld := int64(math.Round(1100 * coef))
	if bars[2].Close != 1090 {
		t.Fatalf("latest close want 1090 got %d", bars[2].Close)
	}
	if bars[1].Close != wantMid {
		t.Fatalf("mid adj close want %d got %d", wantMid, bars[1].Close)
	}
	if bars[0].Close != wantOld {
		t.Fatalf("old adj close want %d got %d", wantOld, bars[0].Close)
	}
	if bars[1].Open != int64(math.Round(1100*coef)) || bars[1].High != int64(math.Round(1150*coef)) {
		t.Fatalf("mid OHLC not adjusted: %+v", bars[1])
	}
	if bars[2].CloseRaw != 1090 || bars[1].CloseRaw != 1118 || bars[0].CloseRaw != 1100 {
		t.Fatalf("raw closes %+v %+v %+v", bars[0], bars[1], bars[2])
	}
	if bars[0].Close == bars[0].CloseRaw {
		t.Fatal("adjusted and raw close should differ after a capital gap")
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

func TestSelectInsCodesFromSearch(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "tests", "fixtures", "tsetmc", "instrument_search_pyazd.json"))
	if err != nil {
		t.Fatal(err)
	}
	hits, err := ParseInstrumentSearch(body)
	if err != nil {
		t.Fatal(err)
	}
	codes := SelectInsCodes("پیزد", hits)
	if len(codes) != 3 {
		t.Fatalf("codes=%v", codes)
	}
	if codes[0] != "32784604551756178" {
		t.Fatalf("expected active listing first, got %v", codes)
	}
}

func TestLatestHistoryDay(t *testing.T) {
	body := []byte(`{"closingPriceDaily":[{"dEven":20260101},{"dEven":20261216},{"dEven":20260301}]}`)
	if got := LatestHistoryDay(body); got != 20261216 {
		t.Fatalf("got %d", got)
	}
}
