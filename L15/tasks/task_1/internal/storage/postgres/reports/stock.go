package reports

import (
	"context"

	"market/internal/model"
)

const (
	productTotalsQuery = `select count(*), coalesce(sum(stock), 0) from products`
	auditTotalQuery    = `select coalesce(sum(delta), 0) from stock_audit`
)

func (r *Repo) Stock(ctx context.Context) (*model.StockReport, error) {
	var report model.StockReport

	err := r.pool.QueryRow(ctx, productTotalsQuery).Scan(&report.Products, &report.Units)
	if err != nil {
		return nil, err
	}

	err = r.pool.QueryRow(ctx, auditTotalQuery).Scan(&report.AuditUnits)
	if err != nil {
		return nil, err
	}

	return &report, nil
}
