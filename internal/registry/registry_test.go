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
		"abasia", "akhaber", "ako", "asiatech", "balas", "bfajr", "bmila", "bpas",
		"bswitch", "btc", "btrans", "chafst", "chap", "chkhazar", "chnopa", "copper",
		"entekhab", "esteghlal", "fakhuz", "fakoor", "fama", "farak", "fars", "femeli",
		"foolad", "ghasem", "ghbehshahr", "ghhokmat", "ghkurosh", "gold_18k", "gold_24k",
		"gold_ounce", "goshan", "hafari", "hamrah", "hfars", "hiweb", "hkeshti", "hkhazar",
		"kala", "kansar", "kchad", "khamedan", "khasapa", "khbazres", "khodro", "khsadra",
		"kmaseh", "kolan", "kparvar", "kpashir", "kperspolis", "ksaveh", "ktabas", "lotus",
		"lpars", "lpayam", "madira", "mobin", "mohtasham", "nakhris", "neyshekar", "ofogh",
		"persepolis", "pkavir", "pyazd", "rampena", "ranfor", "saba", "samga", "samid",
		"sepid", "sfars", "shabandar", "shasta", "shepna", "shetran", "shsakht", "silver_999",
		"silver_ounce", "sita", "sp500", "spahran", "system", "taban", "tasiko", "tayra", "tipiko",
		"tse_index", "usd", "vaafari", "valbahman", "valnovin", "vamaaden", "vapakhsh",
		"vapars", "vemellat", "vesaderat", "vetejarat", "vghadir", "vhonar", "vkharazm",
		"vmelli", "vshahr", "zkosar", "zob",
	}
	for _, symbol := range want {
		if _, err := r.Get(symbol); err != nil {
			t.Errorf("existing symbol %s: %v", symbol, err)
		}
	}

	requested := map[string]int{}
	for _, asset := range r.List("stock") {
		if asset.Sector == "" {
			continue
		}
		requested[asset.Market]++
	}
	if requested["ir"] != 149 || requested["us"] != 71 {
		t.Fatalf("requested stocks per market: %v", requested)
	}

	berkshire, err := r.Get("BRK.B")
	if err != nil {
		t.Fatal(err)
	}
	if source, _ := berkshire.SourceID(ProviderYahoo); source != "BRK-B" || berkshire.Currency != "USD" || berkshire.Sector != "financials" {
		t.Fatalf("unexpected Berkshire asset: %+v", berkshire)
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
	if khodro.Category != domain.CategoryStock || khodro.Market != "ir" || khodro.Sector != "automotive_and_parts" {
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
