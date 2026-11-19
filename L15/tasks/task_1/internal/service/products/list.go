package products

import (
	"context"
	"fmt"

	"market/internal/model"
	"market/internal/model/types/sorting"
	"market/internal/service"
)

func (s *Service) List(ctx context.Context, filter model.ProductFilter) ([]model.Product, int, error) {
	if filter.Sort == "" {
		filter.Sort = sorting.Newest
	}

	if !knownSort(filter.Sort) {
		return nil, 0, fmt.Errorf("sort %q: %w", filter.Sort, &service.InvalidError{Field: service.FieldSort})
	}

	if filter.CategoryID < 0 {
		return nil, 0, fmt.Errorf("category id %d: %w", filter.CategoryID, &service.InvalidError{Field: service.FieldCategoryID})
	}

	if err := service.CheckPage(filter.Page); err != nil {
		return nil, 0, err
	}

	products, total, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list products: %w", service.MapRepoError(err))
	}

	return products, total, nil
}
