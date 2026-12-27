package httpserver

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
)

const maxBodyBytes = 1 << 20

var (
	errMalformedBody = apperror.Invalid("INVALID_REQUEST_BODY", "request body must be a single JSON object with known fields and correct types")
	errBodyTooLarge  = apperror.Invalid("REQUEST_BODY_TOO_LARGE", "request body must be at most 1 MiB")
)

type Request interface {
	Method() string
	Path() string
	PathParam(name string) string
	QueryParam(name string) string
	Header(name string) string
	Body() io.Reader
}

func DecodeJSON(body io.Reader, target any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(nil, io.NopCloser(body), maxBodyBytes))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(target); err != nil {
		return classifyBodyError(err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return classifyBodyError(err)
	}
	return nil
}

func classifyBodyError(err error) error {
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		return apperror.Trace(errBodyTooLarge.WithCause(err))
	}
	return apperror.Trace(errMalformedBody.WithCause(err))
}
