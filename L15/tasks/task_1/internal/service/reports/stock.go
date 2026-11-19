package reports

import (
	"context"
	"fmt"

	"market/internal/model"
	"market/internal/service"
)

func (s *Service) Stock(ctx context.Context) (*model.StockReport, error) {
	report, err := s.repo.Stock(ctx)
	if err != nil {
		return nil, fmt.Errorf("stock report: %w", service.MapRepoError(err))
	}

	return report, nil
}
