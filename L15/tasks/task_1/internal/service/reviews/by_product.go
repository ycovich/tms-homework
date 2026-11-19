package reviews

import (
	"context"
	"fmt"

	"market/internal/model"
	"market/internal/service"
)

func (s *Service) ByProduct(ctx context.Context, productID int64, page model.Page) ([]model.Review, int, error) {
	if err := service.CheckPage(page); err != nil {
		return nil, 0, err
	}

	if _, err := s.products.ByID(ctx, productID); err != nil {
		return nil, 0, fmt.Errorf("list reviews: %w", err)
	}

	reviews, total, err := s.repo.ByProduct(ctx, productID, page)
	if err != nil {
		return nil, 0, fmt.Errorf("list reviews of product %d: %w", productID, service.MapRepoError(err))
	}

	return reviews, total, nil
}
