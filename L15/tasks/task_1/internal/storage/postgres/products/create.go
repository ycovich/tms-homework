package products

import (
	"context"

	"market/internal/model"
)

const createQuery = `
insert into products (category_id, name, description, price)
values ($1, $2, $3, $4)
returning id, stock, created_at, updated_at`

func (r *Repo) Create(ctx context.Context, product *model.Product) error {
	return r.pool.QueryRow(ctx, createQuery, product.CategoryID, product.Name, product.Description, product.Price).
		Scan(&product.ID, &product.Stock, &product.CreatedAt, &product.UpdatedAt)
}
