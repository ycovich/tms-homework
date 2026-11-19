package products

import (
	"context"
	"errors"

	"market/internal/model"
)

func (r *Repo) Update(ctx context.Context, product *model.Product) error {
	// TODO: update products set category_id, name, description, price и updated_at = now() where id = $1
	// returning stock, created_at, updated_at; всё вернувшееся записать в product. Остаток здесь не меняется.
	// Нет строки — pgx.ErrNoRows (само получится из Scan).
	return errors.New("not implemented")
}
