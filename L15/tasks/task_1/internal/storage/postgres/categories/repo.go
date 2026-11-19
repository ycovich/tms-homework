package categories

import (
	"market/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const selectColumns = `select id, name, created_at from categories`

type Repo struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

func scan(row pgx.Row) (model.Category, error) {
	var category model.Category
	err := row.Scan(&category.ID, &category.Name, &category.CreatedAt)

	return category, err
}
