package repository_test

import (
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/repository"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/testcase"
)

type SessionsSuite struct {
	suite.Suite
}

func TestSessionsSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(SessionsSuite))
}

func (s *SessionsSuite) TestStart() {
	type testCase struct {
		submit   answer
		wantCode string
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"returns the session token": {submit: answer{http.StatusOK, `{"session_token":"refresh-1"}`}},
		"recognises wrong credentials": {
			submit: answer{http.StatusBadRequest, `{"ui":{"messages":[{"id":4000006}]}}`}, wantCode: "USER_INVALID_CREDENTIALS",
		},
		"hides that an account is disabled": {submit: answer{http.StatusUnauthorized, `{}`}, wantCode: "USER_INVALID_CREDENTIALS"},
		"treats other rejections as internal": {
			submit: answer{http.StatusBadRequest, `{"ui":{"messages":[{"id":4000001}]}}`}, wantCode: "INTERNAL_ERROR",
		},
		"reports an outage": {submit: answer{http.StatusBadGateway, ``}, wantCode: "IDENTITY_SERVICE_UNAVAILABLE"},
	}, func(t *testing.T, test testCase) {
		service := http.NewServeMux()
		service.HandleFunc("GET /self-service/login/api", respond(answer{http.StatusOK, `{"id":"flow-1"}`}))
		service.HandleFunc("POST /self-service/login", func(w http.ResponseWriter, r *http.Request) {
			body, _ := io.ReadAll(r.Body)
			assert.Equal(t, "flow-1", r.URL.Query().Get("flow"))
			assert.JSONEq(t, `{"method":"password","identifier":"ann@example.com","password":"correct horse"}`, string(body))
			respond(test.submit)(w, r)
		})

		token, err := sessions(t, service).Start(t.Context(), "ann@example.com", "correct horse")

		requireCode(t, test.wantCode, err)
		if test.wantCode == "" {
			assert.Equal(t, "refresh-1", token)
		}
	})
}

func (s *SessionsSuite) TestIssueAccessToken() {
	type testCase struct {
		answer   answer
		wantCode string
	}
	token := "h." + base64.RawURLEncoding.EncodeToString([]byte(`{"exp":1798246425}`)) + ".s"

	testcase.RunParallel(s.T(), map[string]testCase{
		"returns the token and its expiry": {answer: answer{http.StatusOK, `{"tokenized":"` + token + `"}`}},
		"reports an ended session":         {answer: answer{http.StatusUnauthorized, `{}`}, wantCode: "USER_SESSION_ENDED"},
		"reports a missing token":          {answer: answer{http.StatusOK, `{}`}, wantCode: "INTERNAL_ERROR"},
		"reports a missing template":       {answer: answer{http.StatusBadRequest, `{}`}, wantCode: "INTERNAL_ERROR"},
	}, func(t *testing.T, test testCase) {
		service := http.NewServeMux()
		service.HandleFunc("GET /sessions/whoami", func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "movieku", r.URL.Query().Get("tokenize_as"))
			assert.Equal(t, "Bearer refresh-1", r.Header.Get("Authorization"))
			respond(test.answer)(w, r)
		})

		got, err := sessions(t, service).IssueAccessToken(t.Context(), "refresh-1")

		requireCode(t, test.wantCode, err)
		if test.wantCode == "" {
			assert.Equal(t, token, got.Value)
			assert.Equal(t, time.Unix(1798246425, 0).UTC(), got.ExpiresAt)
		}
	})
}

func (s *SessionsSuite) TestEnd() {
	type testCase struct {
		answer   answer
		wantCode string
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"ends the session":           {answer: answer{status: http.StatusNoContent}},
		"accepts an unknown session": {answer: answer{http.StatusForbidden, `{}`}},
		"reports an outage":          {answer: answer{http.StatusBadGateway, ``}, wantCode: "IDENTITY_SERVICE_UNAVAILABLE"},
	}, func(t *testing.T, test testCase) {
		service := http.NewServeMux()
		service.HandleFunc("DELETE /self-service/logout/api", func(w http.ResponseWriter, r *http.Request) {
			body, _ := io.ReadAll(r.Body)
			assert.JSONEq(t, `{"session_token":"refresh-1"}`, string(body))
			respond(test.answer)(w, r)
		})

		requireCode(t, test.wantCode, sessions(t, service).End(t.Context(), "refresh-1"))
	})
}

func requireCode(t *testing.T, want string, err error) {
	t.Helper()
	if want == "" {
		require.NoError(t, err)
		return
	}
	require.Error(t, err)
	require.Equal(t, want, apperror.From(err).Code)
}

func sessions(t *testing.T, service http.Handler) *repository.Sessions {
	t.Helper()
	server := httptest.NewServer(service)
	t.Cleanup(server.Close)
	address, err := url.Parse(server.URL)
	require.NoError(t, err)
	return repository.NewSessions(server.Client(), address)
}
