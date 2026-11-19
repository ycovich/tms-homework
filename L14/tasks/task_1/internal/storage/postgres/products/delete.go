package products

import (
	"context"
	"errors"
)

func (r *Repo) Delete(ctx context.Context, productID int64) error {
	// TODO: delete from products where id = $1; r.pool.Exec, tag.RowsAffected() == 0 — pgx.ErrNoRows.
	// Записи журнала удалит сама база (on delete cascade).
	return errors.New("not implemented")
}
