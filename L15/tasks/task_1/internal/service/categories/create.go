package categories

import (
	"context"
	"fmt"

	"market/internal/model"
	"market/internal/service"
)

func (s *Service) Create(ctx context.Context, category *model.Category) error {
	name, err := normalize(category.Name)
	if err != nil {
		return err
	}

	category.Name = name

	if err = s.repo.Create(ctx, category); err != nil {
		return fmt.Errorf("create category %q: %w", category.Name, service.MapRepoError(err))
	}

	return nil
}
