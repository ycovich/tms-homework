package reviews

import (
	"context"

	"market/internal/model"
)

func (r *Repo) ByProduct(ctx context.Context, productID int64, page model.Page) ([]model.Review, int, error) {
	return nil, 0, errNotImplemented
}
