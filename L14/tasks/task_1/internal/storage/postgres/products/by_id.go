package products

import (
	"context"
	"errors"

	"market/internal/model"
)

func (r *Repo) ByID(ctx context.Context, productID int64) (*model.Product, error) {
	// TODO: один товар по id: selectColumns + where id = $1; scan из repo.go.
	// Нет строки — pgx.ErrNoRows как есть.
	return nil, errors.New("not implemented")
}
