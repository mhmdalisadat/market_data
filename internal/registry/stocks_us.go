package registry

import (
	"strings"

	"github.com/avent/market-data/internal/domain"
)

func usStocks() []domain.Asset {
	return []domain.Asset{
		usStock("NVDA", "NVIDIA", "information_technology"),
		usStock("AAPL", "Apple", "information_technology"),
		usStock("MSFT", "Microsoft", "information_technology"),
		usStock("AVGO", "Broadcom", "information_technology"),
		usStock("ORCL", "Oracle", "information_technology"),
		usStock("AMD", "Advanced Micro Devices", "information_technology"),
		usStock("INTC", "Intel", "information_technology"),

		usStock("GOOGL", "Alphabet", "communication_services"),
		usStock("META", "Meta Platforms", "communication_services"),
		usStock("NFLX", "Netflix", "communication_services"),
		usStock("DIS", "Walt Disney", "communication_services"),
		usStock("T", "AT&T", "communication_services"),
		usStock("TMUS", "T-Mobile", "communication_services"),

		usStock("BRK.B", "Berkshire Hathaway Class B", "financials"),
		usStock("JPM", "JPMorgan Chase", "financials"),
		usStock("BAC", "Bank of America", "financials"),
		usStock("GS", "Goldman Sachs", "financials"),
		usStock("MS", "Morgan Stanley", "financials"),
		usStock("V", "Visa", "financials"),
		usStock("MA", "Mastercard", "financials"),
		usStock("BLK", "BlackRock", "financials"),

		usStock("LLY", "Eli Lilly", "health_care"),
		usStock("JNJ", "Johnson & Johnson", "health_care"),
		usStock("ABBV", "AbbVie", "health_care"),
		usStock("MRK", "Merck", "health_care"),
		usStock("PFE", "Pfizer", "health_care"),
		usStock("ISRG", "Intuitive Surgical", "health_care"),
		usStock("UNH", "UnitedHealth", "health_care"),

		usStock("XOM", "ExxonMobil", "energy"),
		usStock("CVX", "Chevron", "energy"),
		usStock("COP", "ConocoPhillips", "energy"),
		usStock("SLB", "SLB", "energy"),
		usStock("OXY", "Occidental Petroleum", "energy"),
		usStock("EOG", "EOG Resources", "energy"),

		usStock("LIN", "Linde", "materials"),
		usStock("NEM", "Newmont", "materials"),
		usStock("FCX", "Freeport-McMoRan", "materials"),
		usStock("SCCO", "Southern Copper", "materials"),
		usStock("APD", "Air Products", "materials"),
		usStock("ECL", "Ecolab", "materials"),

		usStock("CAT", "Caterpillar", "industrials"),
		usStock("GE", "GE Aerospace", "industrials"),
		usStock("RTX", "RTX Corporation", "industrials"),
		usStock("BA", "Boeing", "industrials"),
		usStock("DE", "Deere & Company", "industrials"),
		usStock("UPS", "UPS", "industrials"),
		usStock("HON", "Honeywell", "industrials"),

		usStock("AMZN", "Amazon", "consumer_discretionary"),
		usStock("TSLA", "Tesla", "consumer_discretionary"),
		usStock("HD", "Home Depot", "consumer_discretionary"),
		usStock("MCD", "McDonald's", "consumer_discretionary"),
		usStock("NKE", "Nike", "consumer_discretionary"),
		usStock("BKNG", "Booking Holdings", "consumer_discretionary"),
		usStock("LOW", "Lowe's", "consumer_discretionary"),

		usStock("WMT", "Walmart", "consumer_staples"),
		usStock("COST", "Costco", "consumer_staples"),
		usStock("KO", "Coca-Cola", "consumer_staples"),
		usStock("PEP", "PepsiCo", "consumer_staples"),
		usStock("PG", "Procter & Gamble", "consumer_staples"),
		usStock("MDLZ", "Mondelez", "consumer_staples"),
		usStock("CL", "Colgate-Palmolive", "consumer_staples"),

		usStock("NEE", "NextEra Energy", "utilities"),
		usStock("DUK", "Duke Energy", "utilities"),
		usStock("SO", "Southern Company", "utilities"),
		usStock("CEG", "Constellation Energy", "utilities"),
		usStock("VST", "Vistra", "utilities"),

		usStock("PLD", "Prologis", "real_estate"),
		usStock("AMT", "American Tower", "real_estate"),
		usStock("EQIX", "Equinix", "real_estate"),
		usStock("O", "Realty Income", "real_estate"),
		usStock("SPG", "Simon Property Group", "real_estate"),
	}
}

func usStock(ticker, name, sector string) domain.Asset {
	symbol := domain.NormalizeSymbol(ticker)
	return domain.Asset{
		ID:        symbol,
		Symbol:    symbol,
		Name:      name,
		Category:  domain.CategoryStock,
		Market:    "us",
		Sector:    sector,
		Ticker:    ticker,
		SourceIDs: map[string]string{ProviderYahoo: strings.ReplaceAll(ticker, ".", "-")},
		Currency:  "USD",
		Unit:      "share",
	}
}
