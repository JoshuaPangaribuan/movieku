package httpserver

import (
	"maps"
	"net/http"
)

type Response struct {
	Status  int
	Headers map[string]string
	Body    any
}

func OK(body any) Response {
	return Response{Status: http.StatusOK, Body: body}
}

func Created(location string, body any) Response {
	return Response{Status: http.StatusCreated, Headers: map[string]string{"Location": location}, Body: body}
}

func NoContent() Response {
	return Response{Status: http.StatusNoContent}
}

func ServiceUnavailable(body any) Response {
	return Response{Status: http.StatusServiceUnavailable, Body: body}
}

func (r Response) WithHeader(name, value string) Response {
	headers := make(map[string]string, len(r.Headers)+1)
	maps.Copy(headers, r.Headers)
	headers[name] = value
	r.Headers = headers
	return r
}
