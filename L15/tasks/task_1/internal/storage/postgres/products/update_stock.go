package products

import (
	"context"

	"market/internal/model"

	"github.com/jackc/pgx/v5"
)

const (
	currentStockQuery = `select stock from products where id = $1`
	setStockQuery     = `
update products
set stock = $2, updated_at = now()
where id = $1
returning stock`
	createStockAuditQuery = `
insert into stock_audit (product_id, type, delta, stock_after)
values ($1, $2, $3, $4)
returning id, created_at`
)

type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func (r *Repo) UpdateStock(ctx context.Context, audit *model.StockAudit) error {
	return changeStock(ctx, r.pool, audit)
}

func changeStock(ctx context.Context, db querier, audit *model.StockAudit) error {
	var stock int
	if err := db.QueryRow(ctx, currentStockQuery, audit.ProductID).Scan(&stock); err != nil {
		return err
	}

	err := db.QueryRow(ctx, setStockQuery, audit.ProductID, stock+audit.Delta).Scan(&audit.StockAfter)
	if err != nil {
		return err
	}

	return db.QueryRow(ctx, createStockAuditQuery,
		audit.ProductID, audit.Type, audit.Delta, audit.StockAfter,
	).Scan(&audit.ID, &audit.CreatedAt)
}
