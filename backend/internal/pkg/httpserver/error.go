package httpserver

import (
	"net/http"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
)

type ErrorBody struct {
	Code    string       `json:"code"`
	Message string       `json:"message"`
	Fields  []FieldError `json:"fields,omitempty"`
}

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

var statusByKind = map[apperror.Kind]int{
	apperror.KindInternal:        http.StatusInternalServerError,
	apperror.KindInvalid:         http.StatusBadRequest,
	apperror.KindUnauthenticated: http.StatusUnauthorized,
	apperror.KindForbidden:       http.StatusForbidden,
	apperror.KindNotFound:        http.StatusNotFound,
	apperror.KindConflict:        http.StatusConflict,
	apperror.KindRateLimited:     http.StatusTooManyRequests,
	apperror.KindUnavailable:     http.StatusServiceUnavailable,
	apperror.KindTimeout:         http.StatusGatewayTimeout,
}

func ErrorResponse(err error) Response {
	appErr := apperror.From(err)
	body := ErrorBody{Code: appErr.Code, Message: appErr.Message}
	for _, field := range appErr.Fields {
		body.Fields = append(body.Fields, FieldError(field))
	}
	response := Response{Status: statusOf(appErr.Kind), Body: body}
	if response.Status == http.StatusUnauthorized {
		return response.WithHeader("WWW-Authenticate", "Bearer")
	}
	return response
}

func statusOf(kind apperror.Kind) int {
	if status, ok := statusByKind[kind]; ok {
		return status
	}
	return http.StatusInternalServerError
}
