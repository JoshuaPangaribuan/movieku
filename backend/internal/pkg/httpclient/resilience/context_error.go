package resilience

import (
	"context"
	"errors"
)

func exposeContextError(ctx context.Context, err error) error {
	ctxErr := ctx.Err()
	if ctxErr == nil {
		return err
	}
	deadlineExpired := errors.Is(context.Cause(ctx), context.DeadlineExceeded)
	if deadlineExpired {
		return context.DeadlineExceeded
	}
	if errors.Is(err, ctxErr) {
		return err
	}
	return errors.Join(ctxErr, err)
}
