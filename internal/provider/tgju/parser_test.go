package tgju

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	path := filepath.Join("..", "..", "..", "tests", "fixtures", "tgju", name)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestParseProfileFixtures(t *testing.T) {
	now := time.Date(2026, 12, 12, 20, 0, 0, 0, time.UTC)
	loc := time.FixedZone("IRST", 3*3600+30*60)

	cases := []struct {
		file     string
		value    int64
		scale    int
		currency string
		unit     string
	}{
		{"profile_geram18.html", 256007000, 0, "IRR", "gram"},
		{"profile_price_dollar_rl.html", 2877500, 0, "IRR", "banknote"},
		{"profile_crypto-bitcoin.html", 4772914, 2, "USD", "coin"},
		{"profile_silver_999.html", 4332000, 0, "IRR", "gram"},
		{"profile_basemetal-copper.html", 5389, 3, "USD", "pound"},
		{"profile_gc30.html", 991798158, 2, "IRR", "point"},
		{"profile_geram24.html", 341339000, 0, "IRR", "gram"},
		{"profile_ons.html", 372594, 2, "USD", "ounce"},
		{"profile_silver.html", 4378, 2, "USD", "ounce"},
	}

	for _, tc := range cases {
		t.Run(tc.file, func(t *testing.T) {
			got, err := ParseProfile(fixture(t, tc.file), now, loc)
			if err != nil {
				t.Fatal(err)
			}
			if got.Value != tc.value || got.Scale != tc.scale {
				t.Fatalf("price=%d scale=%d want %d/%d raw=%s", got.Value, got.Scale, tc.value, tc.scale, got.RawPrice)
			}
			if got.Currency != tc.currency {
				t.Fatalf("currency=%s want %s", got.Currency, tc.currency)
			}
			if tc.unit != "point" && tc.unit != "coin" && got.Unit != tc.unit {
				t.Fatalf("unit=%s want %s", got.Unit, tc.unit)
			}
		})
	}
}

func TestParseProfileRejectsMissingAndInvalidPrice(t *testing.T) {
	now := time.Now()
	if _, err := ParseProfile(fixture(t, "profile_missing_price.html"), now, time.UTC); err == nil {
		t.Fatal("expected missing price error")
	}
	if _, err := ParseProfile(fixture(t, "profile_invalid_price.html"), now, time.UTC); err == nil {
		t.Fatal("expected invalid price error")
	}
}

func TestParseDecimal(t *testing.T) {
	v, scale, err := ParseDecimal("۹,۹۱۷,۹۸۱.۵۸")
	if err != nil {
		t.Fatal(err)
	}
	if v != 991798158 || scale != 2 {
		t.Fatalf("got %d scale %d", v, scale)
	}
}
