package httpclient_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpclient"
)

func TestRetryByMethodAndStatus(t *testing.T) {
	tests := []struct {
		method       string
		status       int
		wantAttempts int
	}{
		{http.MethodGet, http.StatusServiceUnavailable, 3},
		{http.MethodGet, http.StatusTooManyRequests, 3},
		{http.MethodPut, http.StatusInternalServerError, 3},
		{http.MethodDelete, http.StatusBadGateway, 3},
		{http.MethodGet, http.StatusNotFound, 1},
		{http.MethodGet, http.StatusNotImplemented, 1},
		{http.MethodPost, http.StatusServiceUnavailable, 1},
		{http.MethodPatch, http.StatusServiceUnavailable, 1},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+http.StatusText(tt.status), func(t *testing.T) {
			u := newUpstream(t, statuses(tt.status))
			body := mustDo(t, newClient(t, fastRetry), newRequest(t, tt.method, u.URL, ""), tt.status)
			if body != "payload" {
				t.Errorf("body = %q, want the last response intact", body)
			}
			wantAttempts(t, u, tt.wantAttempts)
		})
	}
}

func TestRetriesNetworkErrors(t *testing.T) {
	u := newUpstream(t, func(n int, _ http.ResponseWriter, _ *http.Request) {
		if n == 1 {
			panic(http.ErrAbortHandler)
		}
	})
	mustDo(t, newClient(t, fastRetry), newRequest(t, http.MethodGet, u.URL, ""), http.StatusOK)
	wantAttempts(t, u, 2)
}

func TestRetryAfter(t *testing.T) {
	respond := func(value string) func(int, http.ResponseWriter, *http.Request) {
		return func(n int, w http.ResponseWriter, _ *http.Request) {
			if n == 1 {
				w.Header().Set("Retry-After", value)
				w.WriteHeader(http.StatusTooManyRequests)
			}
		}
	}

	t.Run("waits as long as asked", func(t *testing.T) {
		u := newUpstream(t, respond("1"))
		client := newClient(t, httpclient.WithRetry(httpclient.RetryConfig{BaseDelay: time.Millisecond}))
		start := time.Now()
		mustDo(t, client, newRequest(t, http.MethodGet, u.URL, ""), http.StatusOK)
		if elapsed := time.Since(start); elapsed < time.Second {
			t.Errorf("retried after %s, want at least 1s", elapsed)
		}
	})

	for name, value := range map[string]string{
		"seconds beyond max delay": "3600",
		"date beyond max delay":    time.Now().Add(time.Hour).UTC().Format(http.TimeFormat),
	} {
		t.Run(name, func(t *testing.T) {
			u := newUpstream(t, respond(value))
			mustDo(t, newClient(t, fastRetry), newRequest(t, http.MethodGet, u.URL, ""), http.StatusTooManyRequests)
			wantAttempts(t, u, 1)
		})
	}
}
