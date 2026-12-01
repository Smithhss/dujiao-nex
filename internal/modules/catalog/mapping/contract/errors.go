package contract

import "errors"

var (
	ErrMappingNotFound           = errors.New("product mapping not found")
	ErrMappingAlreadyExists      = errors.New("product mapping already exists for this upstream product")
	ErrInvalidProductBinding     = errors.New("invalid product source binding")
	ErrLocalProductNotFound      = errors.New("local product not found")
	ErrLocalProductSourceExists  = errors.New("local product already has a source on this connection")
	ErrNoSKUMappingMatched       = errors.New("no local sku matched upstream sku")
	ErrUpstreamProductNotFound   = errors.New("upstream product not found")
	ErrMappingInactive           = errors.New("product mapping is inactive")
	ErrMediaRecorderRequired     = errors.New("product mapping media recorder is required")
	ErrUpstreamStockInsufficient = errors.New("upstream stock insufficient")
)
