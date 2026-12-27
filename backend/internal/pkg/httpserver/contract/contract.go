package contract

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/testcase"
)

type NewServer func(config httpserver.Config, outermostFirst ...httpserver.Middleware) httpserver.Server

type Suite struct {
	suite.Suite
	newServer NewServer
}

func Run(t *testing.T, newServer NewServer) {
	t.Helper()
	suite.Run(t, &Suite{newServer: newServer})
}

type echo struct {
	Method string `json:"method"`
	Path   string `json:"path"`
	ID     string `json:"id"`
	Query  string `json:"query"`
	Header string `json:"header"`
	Body   string `json:"body"`
}

func (s *Suite) TestHandlerSeesTheWholeRequest() {
	type testCase struct {
		method   string
		target   string
		body     string
		wantBody string
	}
	server := s.start(func(router httpserver.Router) {
		router.Get("/items/{id}", echoRequest)
		router.Post("/items", echoRequest)
		router.Put("/items/{id}", echoRequest)
		router.Patch("/items/{id}", echoRequest)
		router.Delete("/items/{id}", echoRequest)
	})

	testcase.RunParallel(s.T(), map[string]testCase{
		"GET with path and query": {
			method: http.MethodGet, target: "/items/42?q=a%20b",
			wantBody: `{"method":"GET","path":"/items/42","id":"42","query":"a b","header":"sent","body":""}`,
		},
		"GET with an escaped path": {
			method: http.MethodGet, target: "/items/a%20b",
			wantBody: `{"method":"GET","path":"/items/a b","id":"a b","query":"","header":"sent","body":""}`,
		},
		"POST with a body": {
			method: http.MethodPost, target: "/items", body: "new",
			wantBody: `{"method":"POST","path":"/items","id":"","query":"","header":"sent","body":"new"}`,
		},
		"PUT with path and body": {
			method: http.MethodPut, target: "/items/42", body: "all",
			wantBody: `{"method":"PUT","path":"/items/42","id":"42","query":"","header":"sent","body":"all"}`,
		},
		"PATCH with path and body": {
			method: http.MethodPatch, target: "/items/42", body: "part",
			wantBody: `{"method":"PATCH","path":"/items/42","id":"42","query":"","header":"sent","body":"part"}`,
		},
		"DELETE with path": {
			method: http.MethodDelete, target: "/items/42",
			wantBody: `{"method":"DELETE","path":"/items/42","id":"42","query":"","header":"sent","body":""}`,
		},
	}, func(t *testing.T, test testCase) {
		status, _, body := server.send(t, test.method, test.target, test.body)

		assert.Equal(t, http.StatusOK, status)
		assert.JSONEq(t, test.wantBody, body)
	})
}

func (s *Suite) TestResponseIsWritten() {
	type testCase struct {
		handler         httpserver.Handler
		wantStatus      int
		wantBody        string
		wantLocation    string
		wantContentType string
	}
	const jsonType = "application/json; charset=utf-8"

	testcase.RunParallel(s.T(), map[string]testCase{
		"created with a location": {
			handler:         respond(httpserver.Created("/items/42", map[string]int{"id": 42})),
			wantStatus:      http.StatusCreated,
			wantBody:        `{"id":42}` + "\n",
			wantLocation:    "/items/42",
			wantContentType: jsonType,
		},
		"no content": {
			handler:    respond(httpserver.NoContent()),
			wantStatus: http.StatusNoContent,
		},
		"an error that no middleware handled": {
			handler: func(context.Context, httpserver.Request) (httpserver.Response, error) {
				return httpserver.Response{}, apperror.Conflict("TAKEN", "already taken")
			},
			wantStatus:      http.StatusConflict,
			wantBody:        `{"code":"TAKEN","message":"already taken"}` + "\n",
			wantContentType: jsonType,
		},
	}, func(t *testing.T, test testCase) {
		server := startServer(t, s.newServer, func(router httpserver.Router) { router.Get("/", test.handler) })

		status, header, body := server.send(t, http.MethodGet, "/", "")

		assert.Equal(t, test.wantStatus, status)
		assert.Equal(t, test.wantBody, body)
		assert.Equal(t, test.wantLocation, header.Get("Location"))
		assert.Equal(t, test.wantContentType, header.Get("Content-Type"))
	})
}

func (s *Suite) TestEveryAnswerPassesThroughMiddlewareInOrder() {
	type testCase struct {
		method     string
		target     string
		wantStatus int
		wantBody   string
	}
	server := s.start(
		func(router httpserver.Router) { router.Get("/known", respond(httpserver.NoContent())) },
		appendToTrace("outer"), appendToTrace("inner"),
	)

	testcase.RunParallel(s.T(), map[string]testCase{
		"known route": {method: http.MethodGet, target: "/known", wantStatus: http.StatusNoContent},
		"unknown route": {
			method: http.MethodGet, target: "/unknown", wantStatus: http.StatusNotFound,
			wantBody: `{"code":"ROUTE_NOT_FOUND","message":"route not found"}` + "\n",
		},
		"wrong method": {
			method: http.MethodPost, target: "/known", wantStatus: http.StatusMethodNotAllowed,
			wantBody: `{"code":"METHOD_NOT_ALLOWED","message":"method not allowed"}` + "\n",
		},
	}, func(t *testing.T, test testCase) {
		status, header, body := server.send(t, test.method, test.target, "")

		assert.Equal(t, test.wantStatus, status)
		assert.Equal(t, test.wantBody, body)
		assert.Equal(t, "inner outer", header.Get("Trace"))
	})
}

func (s *Suite) TestStopWaitsForActiveRequests() {
	started, finish := make(chan struct{}), make(chan struct{})
	server := s.start(func(router httpserver.Router) {
		router.Get("/slow", func(context.Context, httpserver.Request) (httpserver.Response, error) {
			close(started)
			<-finish
			return httpserver.NoContent(), nil
		})
	})
	status := make(chan int, 1)
	go func() {
		response, err := http.Get(server.url + "/slow")
		if err != nil {
			status <- 0
			return
		}
		response.Body.Close()
		status <- response.StatusCode
	}()
	<-started

	stopped := make(chan error, 1)
	go func() { stopped <- server.Stop(context.Background()) }()
	select {
	case <-stopped:
		s.Fail("stopped while a request was active")
	case <-time.After(50 * time.Millisecond):
	}
	close(finish)

	s.NoError(<-stopped)
	s.Equal(http.StatusNoContent, <-status)
	s.NoError(<-server.startResult)
}

func (s *Suite) TestStopGivesUpWhenItsTimeRunsOut() {
	started, finish := make(chan struct{}), make(chan struct{})
	defer close(finish)
	server := s.start(func(router httpserver.Router) {
		router.Get("/stuck", func(context.Context, httpserver.Request) (httpserver.Response, error) {
			close(started)
			<-finish
			return httpserver.NoContent(), nil
		})
	})
	go func() {
		if response, err := http.Get(server.url + "/stuck"); err == nil {
			response.Body.Close()
		}
	}()
	<-started
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	s.ErrorIs(server.Stop(ctx), context.DeadlineExceeded)
}

func (s *Suite) TestStartReportsAnAddressInUse() {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	s.Require().NoError(err)
	defer listener.Close()

	s.Error(s.newServer(httpserver.Config{Address: listener.Addr().String()}).Start())
}

func (s *Suite) start(register func(httpserver.Router), outermostFirst ...httpserver.Middleware) *runningServer {
	return startServer(s.T(), s.newServer, register, outermostFirst...)
}

type runningServer struct {
	httpserver.Server
	url         string
	startResult chan error
}

func startServer(t *testing.T, newServer NewServer, register func(httpserver.Router), outermostFirst ...httpserver.Middleware) *runningServer {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	address := listener.Addr().String()
	require.NoError(t, listener.Close())

	server := newServer(httpserver.Config{Address: address}, outermostFirst...)
	register(server)
	running := &runningServer{Server: server, url: "http://" + address, startResult: make(chan error, 1)}
	go func() { running.startResult <- server.Start() }()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = server.Stop(ctx)
	})
	require.Eventually(t, func() bool {
		connection, err := net.Dial("tcp", address)
		if err != nil {
			return false
		}
		return connection.Close() == nil
	}, 5*time.Second, 10*time.Millisecond, "server did not start")
	return running
}

func (r *runningServer) send(t *testing.T, method, target, body string) (int, http.Header, string) {
	t.Helper()
	request, err := http.NewRequestWithContext(t.Context(), method, r.url+target, strings.NewReader(body))
	require.NoError(t, err)
	request.Header.Set("X-Test", "sent")
	response, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	defer response.Body.Close()
	content, err := io.ReadAll(response.Body)
	require.NoError(t, err)
	return response.StatusCode, response.Header, string(content)
}

func echoRequest(_ context.Context, request httpserver.Request) (httpserver.Response, error) {
	body, err := io.ReadAll(request.Body())
	if err != nil {
		return httpserver.Response{}, errors.New("read body")
	}
	return httpserver.OK(echo{
		Method: request.Method(), Path: request.Path(), ID: request.PathParam("id"),
		Query: request.QueryParam("q"), Header: request.Header("X-Test"), Body: string(body),
	}), nil
}

func respond(response httpserver.Response) httpserver.Handler {
	return func(context.Context, httpserver.Request) (httpserver.Response, error) { return response, nil }
}

func appendToTrace(name string) httpserver.Middleware {
	return func(next httpserver.Handler) httpserver.Handler {
		return func(ctx context.Context, request httpserver.Request) (httpserver.Response, error) {
			response, err := next(ctx, request)
			return response.WithHeader("Trace", strings.TrimSpace(response.Headers["Trace"]+" "+name)), err
		}
	}
}
