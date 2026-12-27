package app

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver/middleware"
)

func TestServerAppliesMiddlewareToUnknownRoutes(t *testing.T) {
	t.Parallel()
	address := freeAddress(t)
	application := newFakeBackend().app(address)
	go func() { _ = application.Run(t.Context()) }()
	t.Cleanup(func() { _ = application.Stop() })
	waitUntilReady(t, address)

	response, err := http.Get("http://" + address + "/unknown")

	require.NoError(t, err)
	defer response.Body.Close()
	assert.Equal(t, http.StatusNotFound, response.StatusCode)
	assert.NotEmpty(t, response.Header.Get(middleware.RequestIDHeader))
}
