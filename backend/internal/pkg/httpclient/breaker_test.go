package httpclient_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpclient"
)

func TestCircuitBreakerIsSharedByMethodsAndRecovers(t *testing.T) {
	const openFor = 300 * time.Millisecond
	u := newUpstream(t, statuses(http.StatusServiceUnavailable, http.StatusServiceUnavailable, http.StatusOK))
	client := newClient(t, httpclient.WithCircuitBreaker(httpclient.BreakerConfig{
		MinAttempts: 2, OpenDuration: openFor,
	}))

	mustDo(t, client, newRequest(t, http.MethodPost, u.URL, ""), http.StatusServiceUnavailable)
	mustDo(t, client, newRequest(t, http.MethodGet, u.URL, ""), http.StatusServiceUnavailable)
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		if _, err := client.Do(newRequest(t, method, u.URL, "")); !errors.Is(err, httpclient.ErrCircuitOpen) {
			t.Errorf("%s error = %v, want ErrCircuitOpen", method, err)
		}
	}
	wantAttempts(t, u, 2)

	time.Sleep(openFor + 50*time.Millisecond)
	mustDo(t, client, newRequest(t, http.MethodGet, u.URL, ""), http.StatusOK)
	mustDo(t, client, newRequest(t, http.MethodGet, u.URL, ""), http.StatusOK)
	wantAttempts(t, u, 4)
}

func TestOpenCircuitStopsRetries(t *testing.T) {
	u := newUpstream(t, statuses(http.StatusServiceUnavailable))
	client := newClient(t, fastRetry, httpclient.WithCircuitBreaker(httpclient.BreakerConfig{MinAttempts: 2}))
	if _, err := client.Do(newRequest(t, http.MethodGet, u.URL, "")); !errors.Is(err, httpclient.ErrCircuitOpen) {
		t.Errorf("error = %v, want ErrCircuitOpen", err)
	}
	wantAttempts(t, u, 2)
}

func TestCircuitBreakerIgnoresClientErrors(t *testing.T) {
	u := newUpstream(t, statuses(http.StatusNotFound))
	client := newClient(t, httpclient.WithCircuitBreaker(httpclient.BreakerConfig{MinAttempts: 1}))
	for range 5 {
		mustDo(t, client, newRequest(t, http.MethodGet, u.URL, ""), http.StatusNotFound)
	}
}

func TestCircuitBreakerAndInterruptedCalls(t *testing.T) {
	errCause := errors.New("user left")
	tests := []struct {
		name       string
		newContext func(context.Context) (context.Context, func())
		wantOpen   bool
	}{
		{"cancellation is not a failure", func(ctx context.Context) (context.Context, func()) {
			return context.WithCancel(ctx)
		}, false},
		{"cancellation with a cause is not a failure", func(ctx context.Context) (context.Context, func()) {
			ctx, cancel := context.WithCancelCause(ctx)
			return ctx, func() { cancel(errCause) }
		}, false},
		{"deadline is a failure", func(ctx context.Context) (context.Context, func()) {
			ctx, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
			context.AfterFunc(ctx, cancel)
			return ctx, func() {}
		}, true},
	}
	for _, tt := range tests {
		for _, extra := range [][]httpclient.Option{nil, {httpclient.WithAttemptTimeout(time.Minute)}} {
			name := tt.name
			if extra != nil {
				name += " with attempt timeout"
			}
			t.Run(name, func(t *testing.T) {
				arrived := make(chan struct{})
				u := newUpstream(t, func(n int, _ http.ResponseWriter, r *http.Request) {
					if n == 1 {
						close(arrived)
						<-r.Context().Done()
					}
				})
				client := newClient(t, append(extra, httpclient.WithCircuitBreaker(httpclient.BreakerConfig{MinAttempts: 1}))...)

				ctx, interrupt := tt.newContext(t.Context())
				go func() {
					<-arrived
					interrupt()
				}()
				if _, err := client.Do(newRequest(t, http.MethodGet, u.URL, "").WithContext(ctx)); err == nil {
					t.Fatal("interrupted call succeeded")
				}

				resp, err := client.Do(newRequest(t, http.MethodGet, u.URL, ""))
				if err == nil {
					resp.Body.Close()
				}
				if open := errors.Is(err, httpclient.ErrCircuitOpen); open != tt.wantOpen {
					t.Errorf("breaker open = %t (error %v), want %t", open, err, tt.wantOpen)
				}
			})
		}
	}
}

func TestCancelledTrialDoesNotCloseCircuit(t *testing.T) {
	const openFor = 200 * time.Millisecond
	arrived := make(chan struct{})
	u := newUpstream(t, func(n int, w http.ResponseWriter, r *http.Request) {
		if n == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		close(arrived)
		<-r.Context().Done()
	})
	client := newClient(t, httpclient.WithCircuitBreaker(httpclient.BreakerConfig{MinAttempts: 1, OpenDuration: openFor}))
	mustDo(t, client, newRequest(t, http.MethodGet, u.URL, ""), http.StatusServiceUnavailable)
	time.Sleep(openFor + 50*time.Millisecond)

	ctx, cancel := context.WithCancel(t.Context())
	go func() {
		<-arrived
		cancel()
	}()
	if _, err := client.Do(newRequest(t, http.MethodGet, u.URL, "").WithContext(ctx)); !errors.Is(err, context.Canceled) {
		t.Fatalf("trial error = %v, want Canceled", err)
	}
	if _, err := client.Do(newRequest(t, http.MethodGet, u.URL, "")); !errors.Is(err, httpclient.ErrCircuitOpen) {
		t.Errorf("error = %v, want ErrCircuitOpen", err)
	}
}
