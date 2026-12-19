package domain

// InflationPoint is one published CPI observation.
// Date is the first Gregorian day of the observation period.
type InflationPoint struct {
	Date  string  `json:"date"`
	Year  int     `json:"year,omitempty"`
	Month int     `json:"month,omitempty"`
	Index float64 `json:"index"`
}

// InflationSeries is an official consumer-price index, independent of asset prices.
type InflationSeries struct {
	ID          string           `json:"id"`
	Name        string           `json:"name"`
	Region      string           `json:"region"`
	Source      string           `json:"source"`
	SourceURL   string           `json:"source_url"`
	Frequency   string           `json:"frequency"`
	BaseYear    int              `json:"base_year,omitempty"`
	Unit        string           `json:"unit"`
	RetrievedAt string           `json:"retrieved_at"`
	LastDate    string           `json:"last_date,omitempty"`
	Points      []InflationPoint `json:"points"`
}
