package query

import (
	"context"
	"uuid"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/domain"
)

func (q *UserQuery) Get(ctx context.Context, id uuid.UUID) (domain.User, error) {
	return q.users.Get(ctx, id)
}
