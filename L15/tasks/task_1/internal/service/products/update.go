package products

import (
	"context"
	"fmt"

	"market/internal/model"
	"market/internal/service"
)

func (s *Service) Update(ctx context.Context, product *model.Product) error {
	if err := normalize(product); err != nil {
		return err
	}

	if err := s.repo.Update(ctx, product); err != nil {
		return fmt.Errorf("update product %d: %w", product.ID, service.MapReferenceError(err, service.FieldCategoryID))
	}

	return nil
}
