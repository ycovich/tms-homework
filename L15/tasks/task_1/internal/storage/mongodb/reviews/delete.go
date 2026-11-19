package reviews

import (
	"context"

	"github.com/google/uuid"
)

func (r *Repo) Delete(ctx context.Context, reviewID uuid.UUID) error {
	return errNotImplemented
}
