package tsetmc

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	path := filepath.Join("..", "..", "..", "tests", "fixtures", "tsetmc", name)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestParseMarketWatchFixture(t *testing.T) {
	now := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	loc := time.FixedZone("IRST", 3*3600+30*60)
	got, err := ParseMarketWatch(fixture(t, "marketwatch.json"), now, loc)
	if err != nil {
		t.Fatal(err)
	}

	khodro, ok := got[NormalizeTicker("خودرو")]
	if !ok || khodro.Value != 1017 {
		t.Fatalf("khodro %+v ok=%v", khodro, ok)
	}
	foolad, ok := got[NormalizeTicker("فولاد")]
	if !ok || foolad.Value != 5810 {
		t.Fatalf("foolad %+v ok=%v", foolad, ok)
	}
	femeli, ok := got[NormalizeTicker("فملی")]
	if !ok || femeli.Value != 28130 {
		t.Fatalf("femeli %+v ok=%v", femeli, ok)
	}
	kchad, ok := got[NormalizeTicker("کچاد")]
	if !ok || kchad.Value != 4210 {
		t.Fatalf("kchad %+v ok=%v", kchad, ok)
	}
	fallback, ok := got[NormalizeTicker("تستصفر")]
	if !ok || fallback.Value != 2500 {
		t.Fatalf("fallback %+v ok=%v", fallback, ok)
	}
	if _, ok := got[NormalizeTicker("تستخراب")]; ok {
		t.Fatal("invalid quote should be skipped")
	}
	if khodro.SourceUpdatedAt.IsZero() {
		t.Fatal("expected source time from hEven")
	}
}

func TestParseMarketWatchRejectsEmptyAndInvalidJSON(t *testing.T) {
	now := time.Now()
	if _, err := ParseMarketWatch([]byte(`{"marketwatch":[]}`), now, time.UTC); err == nil {
		t.Fatal("expected empty market watch error")
	}
	if _, err := ParseMarketWatch([]byte(`not-json`), now, time.UTC); err == nil {
		t.Fatal("expected json error")
	}
}

func TestNormalizeTicker(t *testing.T) {
	if got := NormalizeTicker(" فملي "); got != "فملی" {
		t.Fatalf("got %q", got)
	}
	if got := NormalizeTicker("كچاد"); got != "کچاد" {
		t.Fatalf("got %q", got)
	}
}
