package command

import (
	"context"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/domain"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/usecases"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
)

func (c *SessionCommand) Login(ctx context.Context, input usecases.LoginInput) (domain.Session, error) {
	email, err := domain.ParseEmail(input.Email)
	if err != nil {
		return domain.Session{}, apperror.Trace(err)
	}
	refreshToken, err := c.sessions.Start(ctx, email, input.Password)
	if err != nil {
		return domain.Session{}, err
	}
	accessToken, err := c.sessions.IssueAccessToken(ctx, refreshToken)
	if err != nil {
		return domain.Session{}, err
	}
	return domain.Session{AccessToken: accessToken, RefreshToken: refreshToken}, nil
}
