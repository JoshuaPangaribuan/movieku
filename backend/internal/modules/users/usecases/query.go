package usecases

import (
	"context"
	"uuid"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/domain"
)

type UserQuery interface {
	Get(ctx context.Context, id uuid.UUID) (domain.User, error)
}
