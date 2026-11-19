package reviews

import (
	"market/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

func scan(row pgx.Row) (model.Review, error) {
	var review model.Review
	err := row.Scan(&review.ID, &review.ProductID, &review.Author, &review.Rating, &review.Comment, &review.CreatedAt)

	return review, err
}
