package reviews

import (
	"context"

	"market/internal/model"

	"github.com/jackc/pgx/v5"
)

const (
	byProductQuery = `
select id, product_id, author, rating, comment, created_at
from reviews
where product_id = $1
order by created_at desc, id desc
limit $2 offset $3`
	countByProductQuery = `select count(*) from reviews where product_id = $1`
)

func (r *Repo) ByProduct(ctx context.Context, productID int64, page model.Page) ([]model.Review, int, error) {
	var total int
	if err := r.pool.QueryRow(ctx, countByProductQuery, productID).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.pool.Query(ctx, byProductQuery, productID, page.Size, page.Offset())
	if err != nil {
		return nil, 0, err
	}

	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.Review, error) { return scan(row) })

	return list, total, err
}
