package categories

import (
	"context"
	"errors"

	"market/internal/model"
)

func (r *Repo) Rename(ctx context.Context, category *model.Category) error {
	// TODO: update categories set name = $2 where id = $1 returning created_at; created_at записать в category.
	// Нет строки — pgx.ErrNoRows (само получится из Scan). Дубликат имени — ошибка драйвера как есть.
	return errors.New("not implemented")
}
