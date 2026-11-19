package products

import (
	"context"
	"fmt"

	"market/internal/model"
	"market/internal/model/types/stock/change"
	"market/internal/service"
)

func (s *Service) UpdateStock(
	ctx context.Context,
	productID int64,
	changeType change.Type,
	delta int,
) (*model.StockAudit, error) {
	if err := validateStockChange(changeType, delta); err != nil {
		return nil, err
	}

	audit := model.StockAudit{ProductID: productID, Type: changeType, Delta: delta}
	if err := s.repo.UpdateStock(ctx, &audit); err != nil {
		return nil, fmt.Errorf("update stock of product %d by %d: %w", productID, delta, service.MapRepoError(err))
	}

	return &audit, nil
}

func validateStockChange(changeType change.Type, delta int) error {
	minDelta, maxDelta := -MaxStockDelta, MaxStockDelta

	switch changeType {
	case change.Receipt:
		minDelta = 1
	case change.WriteOff:
		maxDelta = -1
	case change.Correction:
	default:
		return fmt.Errorf("stock change type %q: %w", changeType, &service.InvalidError{Field: service.FieldStockChangeType})
	}

	if delta == 0 || delta < minDelta || delta > maxDelta {
		return fmt.Errorf("stock delta %d for %s: %w", delta, changeType,
			&service.InvalidError{Field: service.FieldStockDelta, Min: minDelta, Max: maxDelta})
	}

	return nil
}
