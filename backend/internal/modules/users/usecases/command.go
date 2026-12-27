package usecases

import (
	"context"
	"uuid"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/domain"
)

type UserCommand interface {
	Register(ctx context.Context, input RegisterInput) (uuid.UUID, error)
}

type SessionCommand interface {
	Login(ctx context.Context, input LoginInput) (domain.Session, error)
	Refresh(ctx context.Context, refreshToken string) (domain.AccessToken, error)
	Logout(ctx context.Context, refreshToken string) error
}

type LoginInput struct {
	Email    string
	Password string
}

type RegisterInput struct {
	Email       string
	Password    string
	FirstName   string
	LastName    string
	PhoneNumber *string
	BirthDate   *string
}
