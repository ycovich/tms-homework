package reviews

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const deleteQuery = `delete from reviews where id = $1`

func (r *Repo) Delete(ctx context.Context, reviewID uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, deleteQuery, reviewID)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}
