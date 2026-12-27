package httpclient_test

import (
	"net/http"
	"testing"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpclient"
)

func TestNewRejectsInvalidOptions(t *testing.T) {
	tests := map[string]httpclient.Option{
		"timeout":         httpclient.WithTimeout(0),
		"attempt timeout": httpclient.WithAttemptTimeout(-1),
		"transport":       httpclient.WithTransport(nil),
		"retries":         httpclient.WithRetry(httpclient.RetryConfig{MaxRetries: -1}),
		"delays":          httpclient.WithRetry(httpclient.RetryConfig{BaseDelay: 2, MaxDelay: 1}),
		"failure rate":    httpclient.WithCircuitBreaker(httpclient.BreakerConfig{FailureRate: 1.1}),
		"empty header":    httpclient.WithIdempotencyKey(httpclient.IdempotencyHeader("")),
		"bad header":      httpclient.WithIdempotencyKey(httpclient.IdempotencyHeader("Bad Header")),
		"key func":        httpclient.WithIdempotencyKey(httpclient.IdempotencyKeyFunc(nil)),
	}
	for name, opt := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := httpclient.New(opt); err == nil {
				t.Error("New() error = nil, want an error")
			}
		})
	}
}

func TestDefaultClientHasTimeoutAndDoesNotRetry(t *testing.T) {
	u := newUpstream(t, statuses(http.StatusServiceUnavailable))
	client := newClient(t)
	if client.Timeout != httpclient.DefaultTimeout {
		t.Errorf("Timeout = %s, want %s", client.Timeout, httpclient.DefaultTimeout)
	}
	mustDo(t, client, newRequest(t, http.MethodGet, u.URL, ""), http.StatusServiceUnavailable)
	wantAttempts(t, u, 1)
}
