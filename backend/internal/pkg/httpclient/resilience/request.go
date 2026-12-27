package resilience

import (
	"io"
	"net/http"
)

type nonSeekableBody struct{ io.ReadCloser }

func shallowCopy(req *http.Request) *http.Request {
	return req.WithContext(req.Context())
}

func copyWithNonSeekableBody(req *http.Request) *http.Request {
	copied := shallowCopy(req)
	if req.Body != nil {
		copied.Body = nonSeekableBody{req.Body}
	}
	return copied
}
