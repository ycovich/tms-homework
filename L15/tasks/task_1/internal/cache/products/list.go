package products

import (
	"context"

	"market/internal/model"
)

func (r *Repo) List(ctx context.Context, filter model.ProductFilter) ([]model.Product, int, error) {
	return r.next.List(ctx, filter)
}
