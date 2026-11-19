package categories

import (
	"context"
	"errors"

	"market/internal/model"
)

func (r *Repo) List(ctx context.Context) ([]model.Category, error) {
	// TODO: все категории по имени (order by name).
	// r.pool.Query, потом pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.Category, error) { … }):
	// он сам читает строки, закрывает rows и проверяет ошибку. Можно и руками: defer rows.Close(),
	// цикл rows.Next() + scan(rows), потом rows.Err(). Пустая таблица — пустой, не nil slice.
	return nil, errors.New("not implemented")
}
