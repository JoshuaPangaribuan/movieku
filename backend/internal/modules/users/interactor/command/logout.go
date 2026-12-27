package command

import "context"

func (c *SessionCommand) Logout(ctx context.Context, refreshToken string) error {
	return c.sessions.End(ctx, refreshToken)
}
