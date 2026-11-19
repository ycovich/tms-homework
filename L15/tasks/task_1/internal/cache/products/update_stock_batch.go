package products

import (
	"context"

	"market/internal/model"
)

func (r *Repo) UpdateStockBatch(ctx context.Context, audits []model.StockAudit) error {
	return r.next.UpdateStockBatch(ctx, audits)
}
