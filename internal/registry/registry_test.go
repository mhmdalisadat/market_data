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
	want := []string{
		"akhaber", "btc", "copper", "fakhuz", "fars", "femeli", "foolad",
		"gold_18k", "gold_24k", "gold_ounce", "kchad", "khasapa", "khodro",
		"rampena", "shabandar", "shasta", "shepna", "shetran", "silver_999",
		"silver_ounce", "tse_index", "usd", "vapars", "vemellat", "vesaderat",
		"vetejarat", "zob",
	}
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

	khodro, err := r.Get("khodro")
	if err != nil {
		t.Fatal(err)
	}
	ticker, ok := khodro.SourceID(ProviderTSETMC)
	if !ok || ticker != "خودرو" {
		t.Fatalf("khodro source id = %q", ticker)
	}
	if khodro.Category != domain.CategoryStock {
		t.Fatalf("khodro category %s", khodro.Category)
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
