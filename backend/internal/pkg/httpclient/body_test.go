package httpclient_test

import (
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

func TestFileBodyIsReplayedFromItsOffsetAndClosed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "body.txt")
	if err := os.WriteFile(path, []byte("skip-body"), 0o600); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if _, err := file.Seek(5, io.SeekStart); err != nil {
		t.Fatal(err)
	}

	u := newUpstream(t, statuses(http.StatusServiceUnavailable, http.StatusOK))
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPut, u.URL, file)
	if err != nil {
		t.Fatal(err)
	}
	mustDo(t, newClient(t, fastRetry), req, http.StatusOK)

	wantAttempts(t, u, 2)
	for i, got := range u.received() {
		if got.body != "body" {
			t.Errorf("attempt %d body = %q, want %q", i+1, got.body, "body")
		}
	}
	if err := file.Close(); !errors.Is(err, os.ErrClosed) {
		t.Errorf("file.Close() error = %v, want the client to have closed it already", err)
	}
}
