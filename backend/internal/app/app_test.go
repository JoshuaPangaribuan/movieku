package app

import (
	"context"
	"net"
	"net/http"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/healthcheck"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/healthcheck/httphealth"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
)

type fakeBackend struct {
	requestStarted chan struct{}
	finishRequest  chan struct{}
	closed         atomic.Bool
	closedTooEarly atomic.Bool
}

func newFakeBackend() *fakeBackend {
	return &fakeBackend{requestStarted: make(chan struct{}), finishRequest: make(chan struct{})}
}

func (f *fakeBackend) app(address string) *App {
	server := newServer(httpserver.Config{Address: address})
	server.Get("/ready", func(context.Context, httpserver.Request) (httpserver.Response, error) {
		return httpserver.NoContent(), nil
	})
	server.Get("/slow", func(context.Context, httpserver.Request) (httpserver.Response, error) {
		close(f.requestStarted)
		<-f.finishRequest
		f.closedTooEarly.Store(f.closed.Load())
		return httpserver.NoContent(), nil
	})
	health := healthcheck.New(time.Second, nil)
	httphealth.NewHandler(health).RegisterRoutes(server)
	return &App{
		health:          health,
		address:         address,
		shutdownTimeout: 10 * time.Second,
		server:          server,
		closeResources:  []func(){f.Close},
	}
}

func (f *fakeBackend) Close() { f.closed.Store(true) }

func freeAddress(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	return listener.Addr().String()
}

func waitUntilReady(t *testing.T, address string) {
	t.Helper()
	for range 100 {
		response, err := http.Get("http://" + address + "/ready")
		if err == nil {
			response.Body.Close()
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("app did not start")
}

func TestStopFinishesActiveRequestsBeforeClosingResources(t *testing.T) {
	fake := newFakeBackend()
	address := freeAddress(t)
	application := fake.app(address)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	running := make(chan error, 1)
	go func() { running <- application.Run(ctx) }()
	waitUntilReady(t, address)

	status := make(chan int, 1)
	go func() {
		response, err := http.Get("http://" + address + "/slow")
		if err != nil {
			status <- 0
			return
		}
		response.Body.Close()
		status <- response.StatusCode
	}()
	<-fake.requestStarted

	cancel()
	if err := <-running; err != nil {
		t.Fatalf("Run = %v", err)
	}
	stopping := make(chan error, 1)
	go func() { stopping <- application.Stop() }()
	time.Sleep(50 * time.Millisecond)
	close(fake.finishRequest)

	if err := <-stopping; err != nil {
		t.Errorf("Stop = %v", err)
	}
	if got := <-status; got != http.StatusNoContent {
		t.Errorf("active request status = %d, want it completed", got)
	}
	if fake.closedTooEarly.Load() {
		t.Error("resource closed while a request was active")
	}
	if !fake.closed.Load() {
		t.Error("resource was not closed")
	}
}

func TestDrainingFailsReadinessWhileStillServing(t *testing.T) {
	t.Parallel()
	address := freeAddress(t)
	application := newFakeBackend().app(address)
	application.drainDelay = time.Second
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	running := make(chan error, 1)
	go func() { running <- application.Run(ctx) }()
	t.Cleanup(func() { _ = application.Stop() })
	waitUntilReady(t, address)
	assert.Equal(t, http.StatusOK, statusOf(t, address, httphealth.ReadinessPath))

	cancel()

	require.Eventually(t, func() bool {
		return statusOf(t, address, httphealth.ReadinessPath) == http.StatusServiceUnavailable
	}, 900*time.Millisecond, 10*time.Millisecond)
	assert.Equal(t, http.StatusOK, statusOf(t, address, httphealth.LivenessPath))
	assert.Equal(t, http.StatusNoContent, statusOf(t, address, "/ready"))
	assert.Empty(t, running)
	assert.NoError(t, <-running)
}

func statusOf(t *testing.T, address, path string) int {
	t.Helper()
	response, err := http.Get("http://" + address + path)
	if !assert.NoError(t, err) {
		return 0
	}
	defer response.Body.Close()
	return response.StatusCode
}

func TestRunReportsUnavailableAddressAndStopStillClosesResources(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	fake := newFakeBackend()
	application := fake.app(listener.Addr().String())

	if err := application.Run(t.Context()); err == nil {
		t.Error("Run = nil, want an address error")
	}
	if err := application.Stop(); err != nil {
		t.Errorf("Stop = %v", err)
	}
	if !fake.closed.Load() {
		t.Error("resource was not closed")
	}
}

func TestResourcesCloseNewestFirst(t *testing.T) {
	var closed []string
	application := &App{server: newServer(httpserver.Config{}), closeResources: []func(){
		func() { closed = append(closed, "database") },
		func() { closed = append(closed, "client") },
	}}
	if err := application.Stop(); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(closed, []string{"client", "database"}) {
		t.Errorf("closed = %v", closed)
	}
}
