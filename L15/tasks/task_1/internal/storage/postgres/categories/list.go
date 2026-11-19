package categories

import (
	"context"

	"market/internal/model"

	"github.com/jackc/pgx/v5"
)

const listQuery = selectColumns + ` order by name`

func (r *Repo) List(ctx context.Context) ([]model.Category, error) {
	rows, err := r.pool.Query(ctx, listQuery)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.Category, error) { return scan(row) })
}
