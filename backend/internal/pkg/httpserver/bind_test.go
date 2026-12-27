package httpserver_test

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/testcase"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/validator"
)

type fakeRequest struct {
	path  map[string]string
	query map[string]string
	body  string
}

func (fakeRequest) Method() string                  { return "PUT" }
func (fakeRequest) Path() string                    { return "/items" }
func (r fakeRequest) PathParam(name string) string  { return r.path[name] }
func (r fakeRequest) QueryParam(name string) string { return r.query[name] }
func (fakeRequest) Header(string) string            { return "" }
func (r fakeRequest) Body() io.Reader               { return strings.NewReader(r.body) }

type itemRequest struct {
	ID    string `json:"-" path:"id" validate:"required"`
	Page  int    `json:"-" query:"page" default:"1" validate:"min=1"`
	Sort  string `json:"-" query:"sort"`
	Title string `json:"title" validate:"required"`
}

type BindSuite struct {
	suite.Suite
}

func TestBindSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(BindSuite))
}

func (s *BindSuite) TestFillsRequestFromEverySource() {
	type testCase struct {
		request fakeRequest
		want    itemRequest
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"every value sent": {
			request: fakeRequest{
				path: map[string]string{"id": "42"}, query: map[string]string{"page": "3", "sort": "title"}, body: `{"title":"Dune"}`,
			},
			want: itemRequest{ID: "42", Page: 3, Sort: "title", Title: "Dune"},
		},
		"default used when a query value is missing": {
			request: fakeRequest{path: map[string]string{"id": "42"}, body: `{"title":"Dune"}`},
			want:    itemRequest{ID: "42", Page: 1, Title: "Dune"},
		},
	}, func(t *testing.T, test testCase) {
		var got itemRequest
		handler := httpserver.Bind(validator.New(), func(_ context.Context, request itemRequest) (httpserver.Response, error) {
			got = request
			return httpserver.NoContent(), nil
		})

		response, err := handler(t.Context(), test.request)

		require.NoError(t, err)
		assert.Equal(t, httpserver.NoContent(), response)
		assert.Equal(t, test.want, got)
	})
}

func (s *BindSuite) TestRejectsBadRequestsBeforeTheAction() {
	type testCase struct {
		request  fakeRequest
		wantCode string
	}
	id := map[string]string{"id": "42"}

	testcase.RunParallel(s.T(), map[string]testCase{
		"malformed body":     {fakeRequest{path: id, body: `{`}, "INVALID_REQUEST_BODY"},
		"path value in body": {fakeRequest{path: id, body: `{"title":"Dune","ID":"7"}`}, "INVALID_REQUEST_BODY"},
		"query not a number": {fakeRequest{path: id, query: map[string]string{"page": "x"}, body: `{"title":"Dune"}`}, "INVALID_QUERY_PARAMETER"},
		"explicit zero page": {fakeRequest{path: id, query: map[string]string{"page": "0"}, body: `{"title":"Dune"}`}, "VALIDATION_FAILED"},
		"missing path value": {fakeRequest{body: `{"title":"Dune"}`}, "VALIDATION_FAILED"},
		"missing body value": {fakeRequest{path: id, body: `{}`}, "VALIDATION_FAILED"},
	}, func(t *testing.T, test testCase) {
		handler := httpserver.Bind(validator.New(), func(context.Context, itemRequest) (httpserver.Response, error) {
			t.Error("action was called")
			return httpserver.Response{}, nil
		})

		_, err := handler(t.Context(), test.request)

		require.Error(t, err)
		assert.Equal(t, test.wantCode, apperror.From(err).Code)
	})
}

func (s *BindSuite) TestIgnoresBodyWhenRequestHasNone() {
	type pathOnly struct {
		ID int `path:"id"`
	}
	handler := httpserver.Bind(validator.New(), func(_ context.Context, request pathOnly) (httpserver.Response, error) {
		return httpserver.OK(request.ID), nil
	})

	response, err := handler(s.T().Context(), fakeRequest{path: map[string]string{"id": "42"}, body: "not json"})

	s.Require().NoError(err)
	s.Equal(httpserver.OK(42), response)
}

func (s *BindSuite) TestUnsupportedRequestsFailAtStartup() {
	type testCase struct {
		bind        func()
		wantMessage string
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"not a struct": {bindOnly[string], "must be a struct"},
		"unsupported type": {bindOnly[struct {
			Price float64 `query:"price"`
		}], "must be a string or int"},
		"unexported field": {bindOnly[struct {
			id string `path:"id"`
		}], "must be exported"},
		"invalid default": {bindOnly[struct {
			Page int `query:"page" default:"one"`
		}], "invalid default"},
		"path value also accepted from the body": {bindOnly[struct {
			ID    string `path:"id"`
			Title string `json:"title"`
		}], `needs json:"-"`},
	}, func(t *testing.T, test testCase) {
		defer func() { assert.Contains(t, recover(), test.wantMessage) }()
		test.bind()
	})
}

func bindOnly[Req any]() {
	httpserver.Bind(validator.New(), func(context.Context, Req) (httpserver.Response, error) {
		return httpserver.Response{}, nil
	})
}
