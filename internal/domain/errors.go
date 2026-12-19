package domain

import "errors"

var (
	ErrAssetNotFound        = errors.New("asset not found")
	ErrInvalidSymbol        = errors.New("invalid symbol")
	ErrInvalidCategory      = errors.New("invalid category")
	ErrInvalidPrice         = errors.New("invalid price")
	ErrPriceUnavailable     = errors.New("price unavailable")
	ErrHistoryUnavailable   = errors.New("history unavailable")
	ErrInvalidRange         = errors.New("invalid range")
	ErrProviderFailure      = errors.New("provider failure")
	ErrUnauthorized         = errors.New("unauthorized")
	ErrInflationUnavailable = errors.New("inflation unavailable")
)
