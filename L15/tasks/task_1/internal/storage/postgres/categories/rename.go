package categories

import (
	"context"

	"market/internal/model"
)

const renameQuery = `update categories set name = $2 where id = $1 returning created_at`

func (r *Repo) Rename(ctx context.Context, category *model.Category) error {
	return r.pool.QueryRow(ctx, renameQuery, category.ID, category.Name).Scan(&category.CreatedAt)
}
