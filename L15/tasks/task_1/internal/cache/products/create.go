package products

import (
	"context"

	"market/internal/model"
)

func (r *Repo) Create(ctx context.Context, product *model.Product) error {
	return r.next.Create(ctx, product)
}
