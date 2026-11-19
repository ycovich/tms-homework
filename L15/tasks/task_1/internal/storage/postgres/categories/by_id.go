package categories

import (
	"context"

	"market/internal/model"
)

const byIDQuery = selectColumns + ` where id = $1`

func (r *Repo) ByID(ctx context.Context, categoryID int64) (*model.Category, error) {
	category, err := scan(r.pool.QueryRow(ctx, byIDQuery, categoryID))
	if err != nil {
		return nil, err
	}

	return &category, nil
}
