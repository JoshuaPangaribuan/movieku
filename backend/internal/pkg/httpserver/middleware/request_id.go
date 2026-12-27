package middleware

import (
	"context"
	"crypto/rand"
	"regexp"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
)

const RequestIDHeader = "X-Request-ID"

var safeRequestID = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,128}$`)

type requestIDKey struct{}

func RequestID(next httpserver.Handler) httpserver.Handler {
	return func(ctx context.Context, request httpserver.Request) (httpserver.Response, error) {
		id := request.Header(RequestIDHeader)
		if !safeRequestID.MatchString(id) {
			id = rand.Text()
		}

		response, err := next(context.WithValue(ctx, requestIDKey{}, id), request)
		return response.WithHeader(RequestIDHeader, id), err
	}
}

func RequestIDFrom(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}
