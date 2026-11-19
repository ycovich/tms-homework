package products

import "context"

func (r *Repo) Delete(ctx context.Context, productID int64) error {
	return r.next.Delete(ctx, productID)
}
