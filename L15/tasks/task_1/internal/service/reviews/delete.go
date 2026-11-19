package reviews

import (
	"context"
	"fmt"

	"market/internal/service"

	"github.com/google/uuid"
)

func (s *Service) Delete(ctx context.Context, reviewID uuid.UUID) error {
	if err := s.repo.Delete(ctx, reviewID); err != nil {
		return fmt.Errorf("delete review %s: %w", reviewID, service.MapRepoError(err))
	}

	return nil
}
