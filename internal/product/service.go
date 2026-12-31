package product

import (
	"context"
	"errors"
)

const (
	defaultLimit = 20
	maxLimit     = 100
)

var ErrInvalidProductType = errors.New("product type must be 'physical' or 'digital'")

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, filter ListFilter) (ListResult, error) {
	if filter.ProductType != "" && filter.ProductType != "physical" && filter.ProductType != "digital" {
		return ListResult{}, ErrInvalidProductType
	}

	if filter.Limit <= 0 {
		filter.Limit = defaultLimit
	} else if filter.Limit > maxLimit {
		filter.Limit = maxLimit
	}

	if filter.Offset < 0 {
		filter.Offset = 0
	}

	products, total, err := s.repo.List(ctx, filter)
	if err != nil {
		return ListResult{}, err
	}

	return ListResult{
		Products: products,
		Total:    total,
		Limit:    filter.Limit,
		Offset:   filter.Offset,
	}, nil
}
