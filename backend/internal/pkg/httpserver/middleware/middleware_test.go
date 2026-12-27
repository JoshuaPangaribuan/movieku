package middleware_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver/middleware"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/logger"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/testcase"
)

type fakeRequest struct {
	requestID string
}

func (fakeRequest) Method() string           { return http.MethodGet }
func (fakeRequest) Path() string             { return "/movies" }
func (fakeRequest) PathParam(string) string  { return "" }
func (fakeRequest) QueryParam(string) string { return "" }
func (r fakeRequest) Header(string) string   { return r.requestID }
func (fakeRequest) Body() io.Reader          { return http.NoBody }

func returns(response httpserver.Response, err error) httpserver.Handler {
	return func(context.Context, httpserver.Request) (httpserver.Response, error) { return response, err }
}

type RequestIDSuite struct {
	suite.Suite
}

func TestRequestIDSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(RequestIDSuite))
}

func (s *RequestIDSuite) TestRequestID() {
	type testCase struct {
		incoming string
		wantKept bool
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"generates when missing":     {incoming: "", wantKept: false},
		"keeps a safe id":            {incoming: "gateway-42", wantKept: true},
		"replaces unsafe characters": {incoming: "id\nforged log line", wantKept: false},
		"replaces an oversized id":   {incoming: strings.Repeat("a", 129), wantKept: false},
	}, func(t *testing.T, test testCase) {
		var seenByHandler string
		handler := middleware.RequestID(func(ctx context.Context, _ httpserver.Request) (httpserver.Response, error) {
			seenByHandler = middleware.RequestIDFrom(ctx)
			return httpserver.NoContent(), nil
		})

		response, err := handler(t.Context(), fakeRequest{requestID: test.incoming})

		require.NoError(t, err)
		assert.NotEmpty(t, seenByHandler)
		assert.Equal(t, seenByHandler, response.Headers[middleware.RequestIDHeader])
		assert.Equal(t, test.wantKept, seenByHandler == test.incoming)
	})
}

type LoggedSuite struct {
	suite.Suite
	output   bytes.Buffer
	previous *slog.Logger
}

func TestLoggedSuite(t *testing.T) {
	suite.Run(t, new(LoggedSuite))
}

func (s *LoggedSuite) SetupSuite() {
	s.previous = slog.Default()
	slog.SetDefault(logger.New(&s.output))
}

func (s *LoggedSuite) TearDownSuite() { slog.SetDefault(s.previous) }

func (s *LoggedSuite) serve(handler httpserver.Handler, quietPaths ...string) (httpserver.Response, []map[string]any) {
	s.output.Reset()
	chain := httpserver.Chain(handler, middleware.RequestID, middleware.Logging(quietPaths...), middleware.Errors, middleware.Recover)

	response, err := chain(s.T().Context(), fakeRequest{requestID: "request-1"})

	s.Require().NoError(err)
	var entries []map[string]any
	for line := range bytes.Lines(s.output.Bytes()) {
		var entry map[string]any
		s.Require().NoError(json.Unmarshal(line, &entry))
		s.Equal("request-1", entry["request_id"])
		entries = append(entries, entry)
	}
	return response, entries
}

func (s *LoggedSuite) TestEveryRequestIsLoggedWithItsFinalStatus() {
	secret := errors.New("connection lost")
	tests := map[string]struct {
		handler        httpserver.Handler
		wantLevel      string
		wantStatus     int
		wantCause      string
		wantCauseLevel string
	}{
		"success":      {returns(httpserver.OK("hello"), nil), "INFO", http.StatusOK, "", ""},
		"client error": {returns(httpserver.Response{}, apperror.NotFound("MISSING", "missing")), "INFO", http.StatusNotFound, "MISSING: missing", "WARN"},
		"server error": {returns(httpserver.Response{}, secret), "ERROR", http.StatusInternalServerError, "connection lost", "ERROR"},
	}
	for name, test := range tests {
		s.Run(name, func() {
			response, entries := s.serve(test.handler)

			if test.wantCause != "" {
				s.Require().Len(entries, 2)
				s.Equal(test.wantCause, entries[0]["message"])
				s.Equal(test.wantCauseLevel, entries[0]["level"])
				s.NotContains(response.Body.(httpserver.ErrorBody).Message, test.wantCause)
				entries = entries[1:]
			}
			s.Require().Len(entries, 1)
			s.Equal(test.wantLevel, entries[0]["level"])
			s.Equal(http.MethodGet, entries[0]["method"])
			s.Equal("/movies", entries[0]["path"])
			s.EqualValues(test.wantStatus, entries[0]["status"])
			s.Equal(test.wantStatus, response.Status)
		})
	}
}

func (s *LoggedSuite) TestQuietPathOnlyLogsServerErrors() {
	_, entries := s.serve(returns(httpserver.OK("hello"), nil), "/movies")
	s.Empty(entries)

	_, entries = s.serve(returns(httpserver.ServiceUnavailable("down"), nil), "/movies")
	s.Require().Len(entries, 1)
	s.Equal("ERROR", entries[0]["level"])
}

func (s *LoggedSuite) TestPanicBecomesOneInternalError() {
	const secret = "secret database password"

	var panicLine int
	response, entries := s.serve(func(context.Context, httpserver.Request) (httpserver.Response, error) {
		_, _, line, _ := runtime.Caller(0)
		panicLine = line + 2
		panic(secret)
	})

	s.Equal(http.StatusInternalServerError, response.Status)
	s.Equal(httpserver.ErrorBody{Code: "INTERNAL_ERROR", Message: "internal server error"}, response.Body)
	s.Require().Len(entries, 2)
	s.Equal("panic: "+secret, entries[0]["message"])
	s.Equal(fmt.Sprintf("httpserver/middleware/middleware_test.go:%d", panicLine), entries[0]["source"])
	s.NotEmpty(entries[0]["stack"])
	s.EqualValues(http.StatusInternalServerError, entries[1]["status"])
}
