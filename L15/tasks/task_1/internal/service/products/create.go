package products

import (
	"context"
	"fmt"

	"market/internal/model"
	"market/internal/service"
)

func (s *Service) Create(ctx context.Context, product *model.Product) error {
	if err := normalize(product); err != nil {
		return err
	}

	if err := s.repo.Create(ctx, product); err != nil {
		return fmt.Errorf("create product %q: %w", product.Name, service.MapReferenceError(err, service.FieldCategoryID))
	}

	return nil
}
