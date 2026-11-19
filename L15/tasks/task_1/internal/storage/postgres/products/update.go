package products

import (
	"context"

	"market/internal/model"
)

const updateQuery = `
update products
set category_id = $2, name = $3, description = $4, price = $5, updated_at = now()
where id = $1
returning stock, created_at, updated_at`

func (r *Repo) Update(ctx context.Context, product *model.Product) error {
	return r.pool.QueryRow(ctx, updateQuery,
		product.ID, product.CategoryID, product.Name, product.Description, product.Price,
	).Scan(&product.Stock, &product.CreatedAt, &product.UpdatedAt)
}
