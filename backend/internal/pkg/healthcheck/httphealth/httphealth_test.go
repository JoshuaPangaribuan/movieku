package httphealth_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/healthcheck"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/healthcheck/httphealth"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver/endpointtest"
)

type HandlerSuite struct {
	suite.Suite
}

func TestHandlerSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(HandlerSuite))
}

func registerWith(databaseError error) func(*testing.T, httpserver.Router) *healthcheck.Health {
	return func(_ *testing.T, router httpserver.Router) *healthcheck.Health {
		health := healthcheck.New(time.Second, map[string]healthcheck.Check{
			"database": func(context.Context) error { return databaseError },
			"redis":    func(context.Context) error { return nil },
		})
		httphealth.NewHandler(health).RegisterRoutes(router)
		return health
	}
}

func (s *HandlerSuite) TestHealthyDependencies() {
	endpointtest.Run(s.T(), map[string]endpointtest.Case[*healthcheck.Health]{
		"live": {
			Method: http.MethodGet, Path: "/livez",
			WantStatus: http.StatusOK,
			WantBody:   `{"status":"ok"}`,
		},
		"ready": {
			Method: http.MethodGet, Path: "/readyz",
			WantStatus: http.StatusOK,
			WantBody:   `{"status":"ok","checks":{"database":"ok","redis":"ok"}}`,
		},
		"live while draining": {
			Method: http.MethodGet, Path: "/livez",
			Prepare:    (*healthcheck.Health).StartDraining,
			WantStatus: http.StatusOK,
			WantBody:   `{"status":"ok"}`,
		},
		"not ready while draining": {
			Method: http.MethodGet, Path: "/readyz",
			Prepare:    (*healthcheck.Health).StartDraining,
			WantStatus: http.StatusServiceUnavailable,
			WantBody:   `{"status":"unavailable"}`,
		},
	}, registerWith(nil))
}

func (s *HandlerSuite) TestDatabaseDown() {
	endpointtest.Run(s.T(), map[string]endpointtest.Case[*healthcheck.Health]{
		"still live": {
			Method: http.MethodGet, Path: "/livez",
			WantStatus: http.StatusOK,
			WantBody:   `{"status":"ok"}`,
		},
		"not ready and hides the cause": {
			Method: http.MethodGet, Path: "/readyz",
			WantStatus: http.StatusServiceUnavailable,
			WantBody:   `{"status":"unavailable","checks":{"database":"unavailable","redis":"ok"}}`,
		},
	}, registerWith(errors.New("connection refused")))
}
