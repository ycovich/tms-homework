package products

import (
	"context"

	"market/internal/model"
	"market/internal/model/types/sorting"

	"github.com/jackc/pgx/v5"
)

const (
	filterCondition = ` where ($1::bigint = 0 or category_id = $1)`
	countQuery      = `select count(*) from products` + filterCondition
)

func (r *Repo) List(ctx context.Context, filter model.ProductFilter) ([]model.Product, int, error) {
	var total int
	if err := r.pool.QueryRow(ctx, countQuery, filter.CategoryID).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := selectColumns + filterCondition + ` order by ` + orderBy(filter.Sort) + ` limit $2 offset $3`

	rows, err := r.pool.Query(ctx, query, filter.CategoryID, filter.Page.Size, filter.Page.Offset())
	if err != nil {
		return nil, 0, err
	}

	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.Product, error) { return scan(row) })

	return list, total, err
}

func orderBy(sort sorting.Type) string {
	switch sort {
	case sorting.Name:
		return "name, id"
	case sorting.PriceAsc:
		return "price, id"
	case sorting.PriceDesc:
		return "price desc, id"
	default:
		return "created_at desc, id desc"
	}
}
