package endpointtest

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver/httprouter"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/testcase"
)

type Case[Mocks any] struct {
	Method        string
	Path          string
	Body          string
	Authorization string
	Prepare       func(Mocks)
	WantStatus    int
	WantBody      string
	WantLocation  string
}

func Run[Mocks any](t *testing.T, cases map[string]Case[Mocks], register func(*testing.T, httpserver.Router) Mocks) {
	t.Helper()
	testcase.RunParallel(t, cases, func(t *testing.T, test Case[Mocks]) {
		server := httprouter.New(httpserver.Config{})
		mocks := register(t, server)
		if test.Prepare != nil {
			test.Prepare(mocks)
		}
		response := httptest.NewRecorder()
		request := httptest.NewRequest(test.Method, test.Path, strings.NewReader(test.Body))
		if test.Authorization != "" {
			request.Header.Set("Authorization", test.Authorization)
		}

		server.ServeHTTP(response, request)

		assert.Equal(t, test.WantStatus, response.Code)
		assert.Equal(t, test.WantLocation, response.Header().Get("Location"))
		if test.WantBody == "" {
			assert.Empty(t, response.Body.String())
		} else {
			assert.JSONEq(t, test.WantBody, response.Body.String())
		}
	})
}

func ValidationBody(fields string) string {
	return `{"code":"VALIDATION_FAILED","message":"request is invalid","fields":[` + fields + `]}`
}

func ErrorBody(code, message string) string {
	return `{"code":"` + code + `","message":"` + message + `"}`
}
