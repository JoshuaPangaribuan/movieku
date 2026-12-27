package httpclient_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpclient"
)

func TestIdempotencyKeyIsSharedByAttempts(t *testing.T) {
	const header = "X-Idempotency-Token"
	tests := []struct {
		name, callerKey, wantKey string
	}{
		{"generated", "", "generated-1"},
		{"caller", "booking-42", "booking-42"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u := newUpstream(t, statuses(http.StatusServiceUnavailable, http.StatusServiceUnavailable, http.StatusCreated))
			calls := 0
			client := newClient(t, fastRetry, httpclient.WithIdempotencyKey(
				httpclient.IdempotencyHeader(header),
				httpclient.IdempotencyKeyFunc(func(*http.Request) (string, error) {
					calls++
					return "generated-" + string(rune('0'+calls)), nil
				}),
			))
			req := newRequest(t, http.MethodPost, u.URL, "body")
			if tt.callerKey != "" {
				req.Header.Set(header, tt.callerKey)
			}
			mustDo(t, client, req, http.StatusCreated)

			wantAttempts(t, u, 3)
			for i, got := range u.received() {
				if key := got.header.Get(header); key != tt.wantKey {
					t.Errorf("attempt %d key = %q, want %q", i+1, key, tt.wantKey)
				}
				if got.body != "body" {
					t.Errorf("attempt %d body = %q, want %q", i+1, got.body, "body")
				}
			}
			if got := req.Header.Get(header); got != tt.callerKey {
				t.Errorf("caller's request header changed to %q", got)
			}
		})
	}
}

func TestDefaultIdempotencyKey(t *testing.T) {
	u := newUpstream(t, statuses(http.StatusOK))
	client := newClient(t, httpclient.WithIdempotencyKey())
	for _, method := range []string{http.MethodPost, http.MethodPost, http.MethodGet} {
		mustDo(t, client, newRequest(t, method, u.URL, ""), http.StatusOK)
	}

	var keys []string
	for _, got := range u.received() {
		keys = append(keys, got.header.Get(httpclient.DefaultIdempotencyHeader))
	}
	if keys[0] == "" || keys[0] == keys[1] {
		t.Errorf("POST keys = %q, want two distinct keys", keys[:2])
	}
	if keys[2] != "" {
		t.Errorf("GET key = %q, want none", keys[2])
	}
}

func TestIdempotencyKeySurvivesRedirect(t *testing.T) {
	u := newUpstream(t, func(n int, w http.ResponseWriter, r *http.Request) {
		if n == 1 {
			http.Redirect(w, r, "/moved", http.StatusTemporaryRedirect)
		}
	})
	client := newClient(t, fastRetry, httpclient.WithIdempotencyKey())
	mustDo(t, client, newRequest(t, http.MethodPost, u.URL, "body"), http.StatusOK)

	wantAttempts(t, u, 2)
	got := u.received()
	first := got[0].header.Get(httpclient.DefaultIdempotencyHeader)
	second := got[1].header.Get(httpclient.DefaultIdempotencyHeader)
	if first == "" || first != second {
		t.Errorf("keys = %q and %q, want the same key", first, second)
	}
}

func TestIdempotencyKeyFailureSendsNothing(t *testing.T) {
	errKey := errors.New("no key")
	u := newUpstream(t, statuses(http.StatusOK))
	client := newClient(t, httpclient.WithIdempotencyKey(
		httpclient.IdempotencyKeyFunc(func(*http.Request) (string, error) { return "", errKey }),
	))
	if _, err := client.Do(newRequest(t, http.MethodPost, u.URL, "")); !errors.Is(err, errKey) {
		t.Errorf("error = %v, want %v", err, errKey)
	}
	wantAttempts(t, u, 0)
}
