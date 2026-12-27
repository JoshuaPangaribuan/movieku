package httpserver

import (
	"context"
	"net/http"
	"regexp"
)

type Handler func(ctx context.Context, request Request) (Response, error)

type Router interface {
	Get(path string, handler Handler)
	Post(path string, handler Handler)
	Put(path string, handler Handler)
	Patch(path string, handler Handler)
	Delete(path string, handler Handler)
}

var pathParameter = regexp.MustCompile(`\{(\w+)\}`)

func ColonPath(path string) string {
	return pathParameter.ReplaceAllString(path, ":$1")
}

func RouteNotFound(context.Context, Request) (Response, error) {
	return Response{
		Status: http.StatusNotFound,
		Body:   ErrorBody{Code: "ROUTE_NOT_FOUND", Message: "route not found"},
	}, nil
}

func MethodNotAllowed(context.Context, Request) (Response, error) {
	return Response{
		Status: http.StatusMethodNotAllowed,
		Body:   ErrorBody{Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"},
	}, nil
}
