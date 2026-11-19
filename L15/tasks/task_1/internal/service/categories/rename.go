package categories

import (
	"context"
	"fmt"

	"market/internal/model"
	"market/internal/service"
)

func (s *Service) Rename(ctx context.Context, category *model.Category) error {
	name, err := normalize(category.Name)
	if err != nil {
		return err
	}

	category.Name = name

	if err = s.repo.Rename(ctx, category); err != nil {
		return fmt.Errorf("rename category %d: %w", category.ID, service.MapRepoError(err))
	}

	return nil
}
