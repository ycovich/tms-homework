package products

import (
	"context"
	"fmt"

	"market/internal/model"
	"market/internal/service"
)

func (s *Service) ByID(ctx context.Context, productID int64) (*model.Product, error) {
	product, err := s.repo.ByID(ctx, productID)
	if err != nil {
		return nil, fmt.Errorf("product %d: %w", productID, service.MapRepoError(err))
	}

	return product, nil
}
