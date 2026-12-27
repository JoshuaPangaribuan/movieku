package middleware

import (
	"context"
	"errors"
	"strings"
	"uuid"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
)

const AuthorizationHeader = "Authorization"

var (
	errUnauthenticated    = apperror.Unauthenticated("UNAUTHENTICATED", "a valid access token is required")
	errMissingBearerToken = errors.New("request has no bearer token")
)

type VerifyToken func(token string) (userID uuid.UUID, err error)

type userIDKey struct{}

func Authenticate(verify VerifyToken) httpserver.Middleware {
	return func(next httpserver.Handler) httpserver.Handler {
		return func(ctx context.Context, request httpserver.Request) (httpserver.Response, error) {
			scheme, token, _ := strings.Cut(request.Header(AuthorizationHeader), " ")
			if !strings.EqualFold(scheme, "Bearer") || token == "" {
				return httpserver.Response{}, apperror.Trace(errUnauthenticated.WithCause(errMissingBearerToken))
			}
			userID, err := verify(token)
			if err != nil {
				return httpserver.Response{}, apperror.Trace(errUnauthenticated.WithCause(err))
			}
			return next(context.WithValue(ctx, userIDKey{}, userID), request)
		}
	}
}

func UserIDFrom(ctx context.Context) uuid.UUID {
	id, _ := ctx.Value(userIDKey{}).(uuid.UUID)
	return id
}
