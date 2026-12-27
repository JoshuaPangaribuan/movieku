package httprouter_test

import (
	"testing"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver/contract"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver/httprouter"
)

func TestServerFulfilsContract(t *testing.T) {
	t.Parallel()
	contract.Run(t, func(config httpserver.Config, outermostFirst ...httpserver.Middleware) httpserver.Server {
		return httprouter.New(config, outermostFirst...)
	})
}
