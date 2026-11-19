package categories

import (
	"context"
	"errors"

	"market/internal/model"
)

func (r *Repo) Create(ctx context.Context, category *model.Category) error {
	// TODO: insert into categories (name) … returning id, created_at; записать id и created_at в category.
	// Дубликат имени (без учёта регистра) — ошибку драйвера вернуть как есть: IsUniqueViolation разберёт её.
	return errors.New("not implemented")
}
