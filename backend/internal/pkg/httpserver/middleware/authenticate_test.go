package middleware_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver/middleware"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/testcase"
)

type authorizedRequest struct {
	fakeRequest
	authorization string
}

func (r authorizedRequest) Header(name string) string {
	if name == middleware.AuthorizationHeader {
		return r.authorization
	}
	return ""
}

type AuthenticateSuite struct {
	suite.Suite
}

func TestAuthenticateSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(AuthenticateSuite))
}

func (s *AuthenticateSuite) TestAuthenticate() {
	type testCase struct {
		authorization string
		wantAccepted  bool
	}
	userID := uuid.New()
	verify := func(token string) (uuid.UUID, error) {
		if token != "valid" {
			return uuid.UUID{}, errors.New("invalid token")
		}
		return userID, nil
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"accepts a valid token":           {authorization: "Bearer valid", wantAccepted: true},
		"ignores the case of the scheme":  {authorization: "bearer valid", wantAccepted: true},
		"rejects a missing header":        {authorization: ""},
		"rejects a missing token":         {authorization: "Bearer"},
		"rejects another scheme":          {authorization: "Basic valid"},
		"rejects a token that is invalid": {authorization: "Bearer forged"},
	}, func(t *testing.T, test testCase) {
		var seenByHandler uuid.UUID
		handler := middleware.Authenticate(verify)(func(ctx context.Context, _ httpserver.Request) (httpserver.Response, error) {
			seenByHandler = middleware.UserIDFrom(ctx)
			return httpserver.NoContent(), nil
		})

		_, err := handler(t.Context(), authorizedRequest{authorization: test.authorization})

		if test.wantAccepted {
			require.NoError(t, err)
			assert.Equal(t, userID, seenByHandler)
			return
		}
		response := httpserver.ErrorResponse(err)
		assert.Equal(t, http.StatusUnauthorized, response.Status)
		assert.Equal(t, "Bearer", response.Headers["WWW-Authenticate"])
		assert.Zero(t, seenByHandler)
	})
}
