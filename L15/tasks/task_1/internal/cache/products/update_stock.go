package products

import (
	"context"

	"market/internal/model"
)

func (r *Repo) UpdateStock(ctx context.Context, audit *model.StockAudit) error {
	return r.next.UpdateStock(ctx, audit)
}
