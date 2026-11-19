package categories

import (
	"context"

	"market/internal/model"
)

const createQuery = `insert into categories (name) values ($1) returning id, created_at`

func (r *Repo) Create(ctx context.Context, category *model.Category) error {
	return r.pool.QueryRow(ctx, createQuery, category.Name).Scan(&category.ID, &category.CreatedAt)
}
