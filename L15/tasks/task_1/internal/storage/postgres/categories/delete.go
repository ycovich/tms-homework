package categories

import (
	"context"

	"github.com/jackc/pgx/v5"
)

const deleteQuery = `delete from categories where id = $1`

func (r *Repo) Delete(ctx context.Context, categoryID int64) error {
	tag, err := r.pool.Exec(ctx, deleteQuery, categoryID)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}
