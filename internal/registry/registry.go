package registry

import (
	"fmt"
	"sort"
	"strings"

	"github.com/avent/market-data/internal/domain"
)

// Registry is an in-memory catalog of supported assets.
// New assets can be added here without changing application or transport logic.
type Registry struct {
	bySymbol map[string]domain.Asset
}

func New(assets []domain.Asset) (*Registry, error) {
	r := &Registry{bySymbol: make(map[string]domain.Asset, len(assets))}
	for _, asset := range assets {
		if err := r.add(asset); err != nil {
			return nil, err
		}
	}
	if len(r.bySymbol) == 0 {
		return nil, fmt.Errorf("asset registry is empty")
	}
	return r, nil
}

func (r *Registry) add(asset domain.Asset) error {
	symbol := domain.NormalizeSymbol(asset.Symbol)
	if symbol == "" {
		return fmt.Errorf("asset symbol is required")
	}
	if !asset.Category.Valid() {
		return fmt.Errorf("asset %s has invalid category %q", symbol, asset.Category)
	}
	if asset.Currency == "" || asset.Unit == "" || asset.Name == "" {
		return fmt.Errorf("asset %s is missing name, currency, or unit", symbol)
	}
	if _, exists := r.bySymbol[symbol]; exists {
		return fmt.Errorf("duplicate asset symbol %s", symbol)
	}
	asset.Symbol = symbol
	if asset.ID == "" {
		asset.ID = symbol
	}
	r.bySymbol[symbol] = asset
	return nil
}

func (r *Registry) Get(symbol string) (domain.Asset, error) {
	asset, ok := r.bySymbol[domain.NormalizeSymbol(symbol)]
	if !ok {
		return domain.Asset{}, domain.ErrAssetNotFound
	}
	return asset, nil
}

func (r *Registry) List(category string) []domain.Asset {
	out := make([]domain.Asset, 0, len(r.bySymbol))
	want := strings.ToLower(strings.TrimSpace(category))
	for _, asset := range r.bySymbol {
		if want != "" && string(asset.Category) != want {
			continue
		}
		out = append(out, asset)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Symbol < out[j].Symbol })
	return out
}

func (r *Registry) Categories() []domain.Category {
	seen := map[domain.Category]struct{}{}
	for _, asset := range r.bySymbol {
		seen[asset.Category] = struct{}{}
	}
	out := make([]domain.Category, 0, len(seen))
	for c := range seen {
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func (r *Registry) Len() int { return len(r.bySymbol) }
