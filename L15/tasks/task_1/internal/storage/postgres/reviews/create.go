package reviews

import (
	"context"

	"market/internal/model"
)

const createQuery = `
insert into reviews (id, product_id, author, rating, comment, created_at)
values ($1, $2, $3, $4, $5, $6)`

func (r *Repo) Create(ctx context.Context, review *model.Review) error {
	_, err := r.pool.Exec(ctx, createQuery,
		review.ID, review.ProductID, review.Author, review.Rating, review.Comment, review.CreatedAt)

	return err
}
