package httpclient_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpclient"
)

func TestAttemptTimeout(t *testing.T) {
	hang := func(attempts int) func(int, http.ResponseWriter, *http.Request) {
		return func(n int, w http.ResponseWriter, r *http.Request) {
			if n <= attempts {
				<-r.Context().Done()
				return
			}
			_, _ = io.WriteString(w, "payload")
		}
	}
	limit := httpclient.WithAttemptTimeout(100 * time.Millisecond)

	t.Run("is retried", func(t *testing.T) {
		u := newUpstream(t, hang(1))
		if body := mustDo(t, newClient(t, limit, fastRetry), newRequest(t, http.MethodGet, u.URL, ""), http.StatusOK); body != "payload" {
			t.Errorf("body = %q, want %q", body, "payload")
		}
		wantAttempts(t, u, 2)
	})

	t.Run("is reported", func(t *testing.T) {
		u := newUpstream(t, hang(1))
		_, err := newClient(t, limit).Do(newRequest(t, http.MethodGet, u.URL, ""))
		if !errors.Is(err, httpclient.ErrAttemptTimeout) {
			t.Errorf("error = %v, want ErrAttemptTimeout", err)
		}
		if urlErr, ok := errors.AsType[*url.Error](err); !ok || !urlErr.Timeout() {
			t.Errorf("error = %v, want a url.Error reporting a timeout", err)
		}
	})

	t.Run("does not cut off the body", func(t *testing.T) {
		u := newUpstream(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			_ = http.NewResponseController(w).Flush()
			time.Sleep(250 * time.Millisecond)
			_, _ = io.WriteString(w, "slow")
		})
		if body := mustDo(t, newClient(t, limit), newRequest(t, http.MethodGet, u.URL, ""), http.StatusOK); body != "slow" {
			t.Errorf("body = %q, want %q", body, "slow")
		}
	})
}

func TestOverallTimeoutStopsRetries(t *testing.T) {
	u := newUpstream(t, statuses(http.StatusServiceUnavailable))
	client := newClient(t,
		httpclient.WithTimeout(100*time.Millisecond),
		httpclient.WithRetry(httpclient.RetryConfig{BaseDelay: 10 * time.Second, MaxDelay: 10 * time.Second}),
	)
	start := time.Now()
	_, err := client.Do(newRequest(t, http.MethodGet, u.URL, ""))
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("error = %v, want DeadlineExceeded", err)
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Errorf("call took %s, want it to stop at the timeout", elapsed)
	}
	wantAttempts(t, u, 1)
}
