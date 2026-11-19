package products

import (
	"context"

	"github.com/jackc/pgx/v5"
)

const deleteQuery = `delete from products where id = $1`

func (r *Repo) Delete(ctx context.Context, productID int64) error {
	tag, err := r.pool.Exec(ctx, deleteQuery, productID)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}
