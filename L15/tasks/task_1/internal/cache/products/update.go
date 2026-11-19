package products

import (
	"context"

	"market/internal/model"
)

func (r *Repo) Update(ctx context.Context, product *model.Product) error {
	return r.next.Update(ctx, product)
}
