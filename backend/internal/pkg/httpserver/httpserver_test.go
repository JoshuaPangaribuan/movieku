package httpserver_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/testcase"
)

type HTTPServerSuite struct {
	suite.Suite
}

func TestHTTPServerSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(HTTPServerSuite))
}

func (s *HTTPServerSuite) TestDecodeJSON() {
	type payload struct {
		Name string `json:"name"`
	}
	type testCase struct {
		body     string
		wantCode string
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"single object": {body: `{"name":"Dune"}` + "\n"},
		"empty":         {body: "", wantCode: "INVALID_REQUEST_BODY"},
		"malformed":     {body: `{"name":`, wantCode: "INVALID_REQUEST_BODY"},
		"unknown field": {body: `{"nam":"Dune"}`, wantCode: "INVALID_REQUEST_BODY"},
		"wrong type":    {body: `{"name":1}`, wantCode: "INVALID_REQUEST_BODY"},
		"two objects":   {body: `{"name":"a"}{"name":"b"}`, wantCode: "INVALID_REQUEST_BODY"},
		"trailing {}":   {body: `{"name":"a"}{}`, wantCode: "INVALID_REQUEST_BODY"},
		"too large":     {body: `{"name":"` + strings.Repeat("a", 1<<20) + `"}`, wantCode: "REQUEST_BODY_TOO_LARGE"},
	}, func(t *testing.T, test testCase) {
		var got payload
		err := httpserver.DecodeJSON(strings.NewReader(test.body), &got)

		if test.wantCode == "" {
			require.NoError(t, err)
			assert.Equal(t, "Dune", got.Name)
			return
		}
		require.Error(t, err)
		assert.Equal(t, test.wantCode, apperror.From(err).Code)
		assert.Equal(t, apperror.KindInvalid, apperror.From(err).Kind)
	})
}

func (s *HTTPServerSuite) TestErrorResponsePicksStatusByKind() {
	type testCase struct {
		kind       apperror.Kind
		wantStatus int
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"internal":        {apperror.KindInternal, http.StatusInternalServerError},
		"invalid":         {apperror.KindInvalid, http.StatusBadRequest},
		"unauthenticated": {apperror.KindUnauthenticated, http.StatusUnauthorized},
		"forbidden":       {apperror.KindForbidden, http.StatusForbidden},
		"not found":       {apperror.KindNotFound, http.StatusNotFound},
		"conflict":        {apperror.KindConflict, http.StatusConflict},
		"rate limited":    {apperror.KindRateLimited, http.StatusTooManyRequests},
		"unavailable":     {apperror.KindUnavailable, http.StatusServiceUnavailable},
		"timeout":         {apperror.KindTimeout, http.StatusGatewayTimeout},
		"unknown":         {apperror.Kind(255), http.StatusInternalServerError},
	}, func(t *testing.T, test testCase) {
		assert.Equal(t, test.wantStatus, httpserver.ErrorResponse(&apperror.Error{Kind: test.kind}).Status)
	})
}

func (s *HTTPServerSuite) TestErrorResponseSendsOnlySafeInformation() {
	cause := errors.New("sql: secret table missing")

	got := httpserver.ErrorResponse(apperror.NotFound("MOVIE_NOT_FOUND", "movie not found").WithCause(cause))

	s.Equal(httpserver.ErrorBody{Code: "MOVIE_NOT_FOUND", Message: "movie not found"}, got.Body)
}

func (s *HTTPServerSuite) TestExecuteAnswersBrokenResponsesWithAnInternalError() {
	type testCase struct {
		response httpserver.Response
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"body that is not JSON": {httpserver.OK(make(chan int))},
		"missing status":        {httpserver.Response{}},
	}, func(t *testing.T, test testCase) {
		handler := func(context.Context, httpserver.Request) (httpserver.Response, error) { return test.response, nil }

		got := httpserver.Execute(t.Context(), handler, fakeRequest{})

		assert.Equal(t, http.StatusInternalServerError, got.Status)
		assert.JSONEq(t, `{"code":"INTERNAL_ERROR","message":"internal server error"}`, string(got.Body))
	})
}

func (s *HTTPServerSuite) TestWithHeaderLeavesTheOriginalUnchanged() {
	original := httpserver.Created("/items/42", nil)

	changed := original.WithHeader("X-Request-ID", "request-1")

	s.Equal(map[string]string{"Location": "/items/42"}, original.Headers)
	s.Equal(map[string]string{"Location": "/items/42", "X-Request-ID": "request-1"}, changed.Headers)
}
