package products

import (
	"context"
	"errors"

	"market/internal/model"
)

func (r *Repo) Create(ctx context.Context, product *model.Product) error {
	// TODO: insert into products (category_id, name, description, price) … returning id, stock, created_at, updated_at.
	// Остаток не передаём: новый товар начинается с 0 (default в схеме); всё вернувшееся записать в product.
	// Нет категории или цена <= 0 — ошибки драйвера как есть.
	return errors.New("not implemented")
}
