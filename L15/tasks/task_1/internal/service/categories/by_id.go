package categories

import (
	"context"
	"fmt"

	"market/internal/model"
	"market/internal/service"
)

func (s *Service) ByID(ctx context.Context, categoryID int64) (*model.Category, error) {
	category, err := s.repo.ByID(ctx, categoryID)
	if err != nil {
		return nil, fmt.Errorf("category %d: %w", categoryID, service.MapRepoError(err))
	}

	return category, nil
}
