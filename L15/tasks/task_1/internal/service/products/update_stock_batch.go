package products

import (
	"context"
	"fmt"

	"market/internal/model"
	"market/internal/model/types/stock/change"
	"market/internal/service"
)

func (s *Service) UpdateStockBatch(
	ctx context.Context,
	changeType change.Type,
	lines []model.StockLine,
) ([]model.StockAudit, error) {
	if len(lines) < 1 || len(lines) > MaxStockLines {
		return nil, fmt.Errorf("stock lines %d: %w", len(lines),
			&service.InvalidError{Field: service.FieldStockLines, Min: 1, Max: MaxStockLines})
	}

	audits := make([]model.StockAudit, 0, len(lines))
	listed := make(map[int64]struct{}, len(lines))

	for _, line := range lines {
		if line.ProductID <= 0 {
			return nil, fmt.Errorf("product id %d: %w", line.ProductID,
				&service.InvalidError{Field: service.FieldProductID})
		}

		if _, twice := listed[line.ProductID]; twice {
			return nil, fmt.Errorf("product %d is listed twice: %w", line.ProductID,
				&service.InvalidError{Field: service.FieldProductID})
		}

		if err := validateStockChange(changeType, line.Delta); err != nil {
			return nil, err
		}

		listed[line.ProductID] = struct{}{}

		audits = append(audits, model.StockAudit{ProductID: line.ProductID, Type: changeType, Delta: line.Delta})
	}

	if err := s.repo.UpdateStockBatch(ctx, audits); err != nil {
		return nil, fmt.Errorf("update stock of %d products: %w", len(audits), service.MapRepoError(err))
	}

	return audits, nil
}
