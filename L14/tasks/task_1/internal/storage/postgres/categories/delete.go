package categories

import (
	"context"
	"errors"
)

func (r *Repo) Delete(ctx context.Context, categoryID int64) error {
	// TODO: delete from categories where id = $1.
	// r.pool.Exec возвращает тег команды: tag.RowsAffected() == 0 — вернуть pgx.ErrNoRows.
	// Ошибку внешнего ключа вернуть как есть.
	return errors.New("not implemented")
}
