package products

import (
	"context"

	"market/internal/model"
)

const byIDQuery = selectColumns + ` where id = $1`

func (r *Repo) ByID(ctx context.Context, productID int64) (*model.Product, error) {
	product, err := scan(r.pool.QueryRow(ctx, byIDQuery, productID))
	if err != nil {
		return nil, err
	}

	return &product, nil
}
