package app

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/suite"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/logger"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/validator"
)

type LoggingSuite struct {
	suite.Suite
}

func TestLoggingSuite(t *testing.T) {
	suite.Run(t, new(LoggingSuite))
}

func (s *LoggingSuite) TestErrorsShowWhereTheyStarted() {
	var output bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(logger.New(&output))
	defer slog.SetDefault(previous)
	unreachable, err := pgxpool.New(s.T().Context(), "postgres://app@127.0.0.1:1/movieku?sslmode=disable")
	s.Require().NoError(err)
	defer unreachable.Close()
	server := newServer(httpserver.Config{})
	movies.New(movies.Dependencies{ReadDatabase: unreachable, WriteDatabase: unreachable, Validator: validator.New()}).RegisterRoutes(server)

	for path, want := range map[string]struct{ level, source string }{
		"/api/v1/genres":              {"ERROR", `^repository/genres\.go:\d+$`},
		"/api/v1/movies":              {"ERROR", `^repository/movies\.go:\d+$`},
		"/api/v1/movies?genre=%20%21": {"WARN", `^interactor/query/list_movies\.go:\d+$`},
		"/api/v1/movies/not-a-uuid":   {"WARN", `^validator/validator\.go:\d+$`},
		"/api/v1/movies?page=x":       {"WARN", `^httpserver/bind\.go:\d+$`},
	} {
		s.Run(path, func() {
			output.Reset()

			server.(http.Handler).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, nil))

			line, _, _ := bytes.Cut(output.Bytes(), []byte("\n"))
			s.T().Logf("%s", line)
			var entry map[string]any
			s.Require().NoError(json.Unmarshal(line, &entry))
			s.Equal(want.level, entry["level"])
			s.Regexp(want.source, entry["source"])
		})
	}
}
