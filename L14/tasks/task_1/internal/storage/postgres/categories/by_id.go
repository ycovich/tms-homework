package categories

import (
	"context"
	"errors"

	"market/internal/model"
)

func (r *Repo) ByID(ctx context.Context, categoryID int64) (*model.Category, error) {
	// TODO: одна категория по id: select … where id = $1 (selectColumns и scan уже есть в repo.go).
	// r.pool.QueryRow(ctx, …). Нет строки — вернуть pgx.ErrNoRows как есть: IsNotFound ждёт именно её.
	return nil, errors.New("not implemented")
}
