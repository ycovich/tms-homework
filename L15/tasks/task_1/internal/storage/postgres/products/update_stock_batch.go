package products

import (
	"context"
	"fmt"

	"market/internal/model"

	"github.com/jackc/pgx/v5"
)

func (r *Repo) UpdateStockBatch(ctx context.Context, audits []model.StockAudit) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		for i := range audits {
			if err := changeStock(ctx, tx, &audits[i]); err != nil {
				return fmt.Errorf("product %d: %w", audits[i].ProductID, err)
			}
		}

		return nil
	})
}
