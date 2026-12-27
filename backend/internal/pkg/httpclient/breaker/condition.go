package breaker

import (
	"context"
	"errors"
	"net/http"
)

func isFailure(resp *http.Response, err error, isTrial bool) bool {
	cancelledByCaller := errors.Is(err, context.Canceled)
	if cancelledByCaller {
		inconclusiveTrial := isTrial
		return inconclusiveTrial
	}
	return err != nil || isFailureStatus(resp.StatusCode)
}

func isFailureStatus(status int) bool {
	return status >= http.StatusInternalServerError
}
