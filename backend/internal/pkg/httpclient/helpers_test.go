package httpclient_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpclient"
)

var fastRetry = httpclient.WithRetry(httpclient.RetryConfig{
	MaxRetries: 2,
	BaseDelay:  time.Millisecond,
	MaxDelay:   5 * time.Millisecond,
})

type received struct {
	header http.Header
	body   string
}

type upstream struct {
	*httptest.Server
	mu       sync.Mutex
	requests []received
}

func newUpstream(t *testing.T, respond func(n int, w http.ResponseWriter, r *http.Request)) *upstream {
	t.Helper()
	u := &upstream{}
	u.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		u.mu.Lock()
		u.requests = append(u.requests, received{r.Header.Clone(), string(body)})
		n := len(u.requests)
		u.mu.Unlock()
		respond(n, w, r)
	}))
	t.Cleanup(u.Close)
	return u
}

func (u *upstream) received() []received {
	u.mu.Lock()
	defer u.mu.Unlock()
	return slices.Clone(u.requests)
}

func statuses(codes ...int) func(int, http.ResponseWriter, *http.Request) {
	return func(n int, w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(codes[min(n, len(codes))-1])
		_, _ = io.WriteString(w, "payload")
	}
}

func newClient(t *testing.T, opts ...httpclient.Option) *http.Client {
	t.Helper()
	client, err := httpclient.New(opts...)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(client.CloseIdleConnections)
	return client
}

func newRequest(t *testing.T, method, target, body string) *http.Request {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, target, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	return req
}

func mustDo(t *testing.T, client *http.Client, req *http.Request, wantStatus int) string {
	t.Helper()
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != wantStatus {
		t.Fatalf("status = %d, want %d", resp.StatusCode, wantStatus)
	}
	return string(body)
}

func wantAttempts(t *testing.T, u *upstream, want int) {
	t.Helper()
	if got := len(u.received()); got != want {
		t.Errorf("upstream received %d requests, want %d", got, want)
	}
}
