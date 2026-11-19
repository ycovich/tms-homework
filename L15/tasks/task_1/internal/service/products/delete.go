package products

import (
	"context"
	"fmt"

	"market/internal/service"
)

func (s *Service) Delete(ctx context.Context, productID int64) error {
	if err := s.repo.Delete(ctx, productID); err != nil {
		return fmt.Errorf("delete product %d: %w", productID, service.MapRepoError(err))
	}

	return nil
}
