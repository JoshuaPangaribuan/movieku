package command

import (
	"context"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/domain"
)

func (c *SessionCommand) Refresh(ctx context.Context, refreshToken string) (domain.AccessToken, error) {
	return c.sessions.IssueAccessToken(ctx, refreshToken)
}
