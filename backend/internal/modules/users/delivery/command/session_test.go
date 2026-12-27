package command_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/delivery/command"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/domain"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/mocks"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/usecases"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver/endpointtest"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/validator"
)

const (
	loginPath   = "/api/v1/auth/login"
	refreshPath = "/api/v1/auth/refresh"
	logoutPath  = "/api/v1/auth/logout"
	loginBody   = `{"email": "ann@example.com", "password": "correct horse"}`
	tokenBody   = `{"refresh_token": "refresh-1"}`
)

var accessToken = domain.AccessToken{Value: "access-1", ExpiresAt: time.Date(2026, time.December, 26, 9, 0, 0, 0, time.UTC)}

type sessionCase = endpointtest.Case[*mocks.SessionCommand]

func runSessionCases(t *testing.T, cases map[string]sessionCase) {
	t.Helper()
	endpointtest.Run(t, cases, func(t *testing.T, router httpserver.Router) *mocks.SessionCommand {
		sessions := mocks.NewSessionCommand(t)
		command.NewHandler(mocks.NewUserCommand(t), sessions).RegisterRoutes(router, validator.New())
		return sessions
	})
}

func (s *CommandSuite) TestLogin() {
	loginReturns := func(session domain.Session, err error) func(*mocks.SessionCommand) {
		input := usecases.LoginInput{Email: "ann@example.com", Password: "correct horse"}
		return func(m *mocks.SessionCommand) { m.EXPECT().Login(mock.Anything, input).Return(session, err) }
	}

	runSessionCases(s.T(), map[string]sessionCase{
		"returns both tokens": {
			Method: http.MethodPost, Path: loginPath, Body: loginBody,
			Prepare:    loginReturns(domain.Session{AccessToken: accessToken, RefreshToken: "refresh-1"}, nil),
			WantStatus: http.StatusOK,
			WantBody:   `{"token_type":"Bearer","access_token":"access-1","expires_at":"2026-12-26T09:00:00Z","refresh_token":"refresh-1"}`,
		},
		"requires email and password": {
			Method: http.MethodPost, Path: loginPath, Body: `{}`,
			WantStatus: http.StatusBadRequest,
			WantBody:   endpointtest.ValidationBody(`{"field":"email","message":"is required"},{"field":"password","message":"is required"}`),
		},
		"reports wrong credentials": {
			Method: http.MethodPost, Path: loginPath, Body: loginBody,
			Prepare:    loginReturns(domain.Session{}, domain.ErrInvalidCredentials),
			WantStatus: http.StatusUnauthorized,
			WantBody:   endpointtest.ErrorBody("USER_INVALID_CREDENTIALS", "email or password is incorrect"),
		},
	})
}

func (s *CommandSuite) TestRefresh() {
	refreshReturns := func(token domain.AccessToken, err error) func(*mocks.SessionCommand) {
		return func(m *mocks.SessionCommand) { m.EXPECT().Refresh(mock.Anything, "refresh-1").Return(token, err) }
	}

	runSessionCases(s.T(), map[string]sessionCase{
		"returns a new access token": {
			Method: http.MethodPost, Path: refreshPath, Body: tokenBody,
			Prepare:    refreshReturns(accessToken, nil),
			WantStatus: http.StatusOK,
			WantBody:   `{"token_type":"Bearer","access_token":"access-1","expires_at":"2026-12-26T09:00:00Z"}`,
		},
		"rejects a token that cannot be a header": {
			Method: http.MethodPost, Path: refreshPath, Body: `{"refresh_token": "a\nb"}`,
			WantStatus: http.StatusBadRequest,
			WantBody:   endpointtest.ValidationBody(`{"field":"refresh_token","message":"is invalid"}`),
		},
		"reports an ended session": {
			Method: http.MethodPost, Path: refreshPath, Body: tokenBody,
			Prepare:    refreshReturns(domain.AccessToken{}, domain.ErrSessionEnded),
			WantStatus: http.StatusUnauthorized,
			WantBody:   endpointtest.ErrorBody("USER_SESSION_ENDED", "session has ended, log in again"),
		},
	})
}

func (s *CommandSuite) TestLogout() {
	runSessionCases(s.T(), map[string]sessionCase{
		"returns no content": {
			Method: http.MethodPost, Path: logoutPath, Body: tokenBody,
			Prepare:    func(m *mocks.SessionCommand) { m.EXPECT().Logout(mock.Anything, "refresh-1").Return(nil) },
			WantStatus: http.StatusNoContent,
		},
		"requires a refresh token": {
			Method: http.MethodPost, Path: logoutPath, Body: `{}`,
			WantStatus: http.StatusBadRequest,
			WantBody:   endpointtest.ValidationBody(`{"field":"refresh_token","message":"is required"}`),
		},
	})
}
