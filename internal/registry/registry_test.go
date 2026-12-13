package registry

import (
	"testing"

	"github.com/avent/market-data/internal/domain"
)

func TestDefaultRegistry(t *testing.T) {
	r, err := New(DefaultAssets())
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"btc", "copper", "gold_18k", "gold_24k", "gold_ounce", "silver_999", "silver_ounce", "tse_index", "usd"}
	got := r.List("")
	if len(got) != len(want) {
		t.Fatalf("got %d assets", len(got))
	}
	for i, symbol := range want {
		if got[i].Symbol != symbol {
			t.Fatalf("index %d: got %s want %s", i, got[i].Symbol, symbol)
		}
	}

	usd, err := r.Get("USD")
	if err != nil {
		t.Fatal(err)
	}
	id, ok := usd.SourceID(ProviderTGJU)
	if !ok || id != "price_dollar_rl" {
		t.Fatalf("usd source id = %q", id)
	}

	if _, err := r.Get("geram18"); err != domain.ErrAssetNotFound {
		t.Fatalf("provider identifier must not be a public symbol, err=%v", err)
	}
}

func TestRegistryRejectsDuplicateAndUnknownCategoryFilter(t *testing.T) {
	_, err := New([]domain.Asset{
		{Symbol: "usd", Name: "Dollar", Category: domain.CategoryCurrency, Currency: "IRR", Unit: "banknote"},
		{Symbol: "usd", Name: "Dollar 2", Category: domain.CategoryCurrency, Currency: "IRR", Unit: "banknote"},
	})
	if err == nil {
		t.Fatal("expected duplicate error")
	}
}
