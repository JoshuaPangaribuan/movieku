package command

import (
	"context"
	"uuid"
)

func (c *MovieCommand) Delete(ctx context.Context, id uuid.UUID) error {
	return c.movies.Delete(ctx, id)
}
