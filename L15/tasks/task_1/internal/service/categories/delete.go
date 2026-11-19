package categories

import (
	"context"
	"fmt"

	"market/internal/service"
)

func (s *Service) Delete(ctx context.Context, categoryID int64) error {
	if err := s.repo.Delete(ctx, categoryID); err != nil {
		return fmt.Errorf("delete category %d: %w", categoryID, service.MapRepoError(err))
	}

	return nil
}
