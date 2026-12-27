package usecases

import (
	"context"
	"uuid"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/domain"
)

type UserRepository interface {
	Register(ctx context.Context, profile domain.Profile, password string) (uuid.UUID, error)
	Get(ctx context.Context, id uuid.UUID) (domain.User, error)
}

type SessionRepository interface {
	Start(ctx context.Context, email domain.Email, password string) (refreshToken string, err error)
	IssueAccessToken(ctx context.Context, refreshToken string) (domain.AccessToken, error)
	End(ctx context.Context, refreshToken string) error
}
