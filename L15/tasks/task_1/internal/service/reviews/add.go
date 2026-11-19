package reviews

import (
	"context"
	"fmt"
	"time"

	"market/internal/model"
	"market/internal/service"

	"github.com/google/uuid"
)

func (s *Service) Add(ctx context.Context, review *model.Review) error {
	if err := normalize(review); err != nil {
		return err
	}

	if _, err := s.products.ByID(ctx, review.ProductID); err != nil {
		return fmt.Errorf("add review: %w", err)
	}

	reviewID, err := uuid.NewV7()
	if err != nil {
		return fmt.Errorf("new review id: %w", err)
	}

	review.ID = reviewID
	review.CreatedAt = time.Now().UTC().Truncate(time.Millisecond)

	if err = s.repo.Create(ctx, review); err != nil {
		return fmt.Errorf("add review to product %d: %w", review.ProductID,
			service.MapReferenceError(err, service.FieldProductID))
	}

	return nil
}
