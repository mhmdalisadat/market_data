package provider

import (
	"context"
	"testing"

	"github.com/avent/market-data/internal/domain"
)

type stubProvider struct {
	name  string
	calls int
	value int64
}

func (s *stubProvider) Name() string { return s.name }

func (s *stubProvider) Fetch(_ context.Context, asset domain.Asset) (domain.Price, error) {
	s.calls++
	return domain.Price{
		Symbol:   asset.Symbol,
		Value:    s.value,
		Currency: asset.Currency,
		Unit:     asset.Unit,
		Provider: s.name,
	}, nil
}

func (s *stubProvider) FetchBatch(ctx context.Context, assets []domain.Asset) (map[string]domain.Price, error) {
	s.calls++
	out := make(map[string]domain.Price, len(assets))
	for _, asset := range assets {
		price, err := s.Fetch(ctx, asset)
		if err != nil {
			return out, err
		}
		out[asset.Symbol] = price
	}
	s.calls--
	return out, nil
}

func TestRouterDispatchesBySourceID(t *testing.T) {
	tgju := &stubProvider{name: "tgju", value: 11}
	tsetmc := &stubProvider{name: "tsetmc", value: 22}
	router, err := NewRouter(tgju, tsetmc)
	if err != nil {
		t.Fatal(err)
	}

	usd := domain.Asset{Symbol: "usd", SourceIDs: map[string]string{"tgju": "price_dollar_rl"}, Currency: "IRR", Unit: "banknote"}
	stock := domain.Asset{Symbol: "khodro", SourceIDs: map[string]string{"tsetmc": "خودرو"}, Currency: "IRR", Unit: "share"}

	gotUSD, err := router.Fetch(context.Background(), usd)
	if err != nil {
		t.Fatal(err)
	}
	if gotUSD.Provider != "tgju" || gotUSD.Value != 11 {
		t.Fatalf("usd %+v", gotUSD)
	}

	batch, err := router.FetchBatch(context.Background(), []domain.Asset{usd, stock})
	if err != nil {
		t.Fatal(err)
	}
	if batch["usd"].Provider != "tgju" || batch["khodro"].Provider != "tsetmc" || batch["khodro"].Value != 22 {
		t.Fatalf("batch %+v", batch)
	}
}
