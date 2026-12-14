package registry

import "github.com/avent/market-data/internal/domain"

const (
	ProviderTGJU   = "tgju"
	ProviderTSETMC = "tsetmc"
)

// DefaultAssets is the initial catalog requested for this service.
// TGJU profile identifiers were verified against live profile pages.
// TSETMC tickers are the Persian symbols used by the market watch JSON feed.
// gc30 is the current Tehran Stock Exchange overall index.
// The older bourse profile is intentionally excluded because it is stale.
func DefaultAssets() []domain.Asset {
	return []domain.Asset{
		{
			ID:       "gold_18k",
			Symbol:   "gold_18k",
			Name:     "Gold 18K / 750",
			Category: domain.CategoryGold,
			SourceIDs: map[string]string{
				ProviderTGJU: "geram18",
			},
			Currency: "IRR",
			Unit:     "gram",
		},
		{
			ID:       "gold_24k",
			Symbol:   "gold_24k",
			Name:     "Gold 24K",
			Category: domain.CategoryGold,
			SourceIDs: map[string]string{
				ProviderTGJU: "geram24",
			},
			Currency: "IRR",
			Unit:     "gram",
		},
		{
			ID:       "gold_ounce",
			Symbol:   "gold_ounce",
			Name:     "Gold Ounce",
			Category: domain.CategoryGold,
			SourceIDs: map[string]string{
				ProviderTGJU: "ons",
			},
			Currency: "USD",
			Unit:     "ounce",
		},
		{
			ID:       "silver_999",
			Symbol:   "silver_999",
			Name:     "Silver 999",
			Category: domain.CategorySilver,
			SourceIDs: map[string]string{
				ProviderTGJU: "silver_999",
			},
			Currency: "IRR",
			Unit:     "gram",
		},
		{
			ID:       "silver_ounce",
			Symbol:   "silver_ounce",
			Name:     "Silver Ounce",
			Category: domain.CategorySilver,
			SourceIDs: map[string]string{
				ProviderTGJU: "silver",
			},
			Currency: "USD",
			Unit:     "ounce",
		},
		{
			ID:       "copper",
			Symbol:   "copper",
			Name:     "Copper",
			Category: domain.CategoryMetal,
			SourceIDs: map[string]string{
				ProviderTGJU: "basemetal-copper",
			},
			Currency: "USD",
			Unit:     "pound",
		},
		{
			ID:       "usd",
			Symbol:   "usd",
			Name:     "US Dollar Free Market",
			Category: domain.CategoryCurrency,
			SourceIDs: map[string]string{
				ProviderTGJU: "price_dollar_rl",
			},
			Currency: "IRR",
			Unit:     "banknote",
		},
		{
			ID:       "btc",
			Symbol:   "btc",
			Name:     "Bitcoin",
			Category: domain.CategoryCrypto,
			SourceIDs: map[string]string{
				ProviderTGJU: "crypto-bitcoin",
			},
			Currency: "USD",
			Unit:     "coin",
		},
		{
			ID:       "tse_index",
			Symbol:   "tse_index",
			Name:     "Tehran Stock Exchange Overall Index",
			Category: domain.CategoryIndex,
			SourceIDs: map[string]string{
				ProviderTGJU: "gc30",
			},
			Currency: "IRR",
			Unit:     "point",
		},
		stockAsset("khodro", "Iran Khodro", "خودرو"),
		stockAsset("foolad", "Mobarakeh Steel", "فولاد"),
		stockAsset("shasta", "Social Security Investment Co", "شستا"),
		stockAsset("femeli", "National Iranian Copper", "فملي"),
		stockAsset("shabandar", "Bandar Abbas Oil Refining", "شبندر"),
		stockAsset("shepna", "Esfahan Oil Refining", "شپنا"),
		stockAsset("shetran", "Tehran Oil Refining", "شتران"),
		stockAsset("vemellat", "Bank Mellat", "وبملت"),
		stockAsset("vetejarat", "Bank Tejarat", "وتجارت"),
		stockAsset("vesaderat", "Bank Saderat", "وبصادر"),
		stockAsset("vapars", "Bank Parsian", "وپارس"),
		stockAsset("khasapa", "SAIPA", "خساپا"),
		stockAsset("zob", "Esfahan Steel", "ذوب"),
		stockAsset("fakhuz", "Khuzestan Steel", "فخوز"),
		stockAsset("fars", "Persian Gulf Petrochemical", "فارس"),
		stockAsset("rampena", "MAPNA Group", "رمپنا"),
		stockAsset("akhaber", "Telecommunication Company of Iran", "اخابر"),
		stockAsset("kchad", "Chadormalu Mining and Industrial", "كچاد"),
	}
}

func stockAsset(symbol, name, ticker string) domain.Asset {
	return domain.Asset{
		ID:       symbol,
		Symbol:   symbol,
		Name:     name,
		Category: domain.CategoryStock,
		SourceIDs: map[string]string{
			ProviderTSETMC: ticker,
		},
		Currency: "IRR",
		Unit:     "share",
	}
}
