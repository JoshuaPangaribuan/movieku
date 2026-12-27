package httpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/logger"
)

const jsonContentType = "application/json; charset=utf-8"

var errMissingStatus = errors.New("handler returned a response without a status")

type EncodedResponse struct {
	Status  int
	Headers map[string]string
	Body    []byte
}

func Execute(ctx context.Context, handler Handler, request Request) EncodedResponse {
	response, err := handler(ctx, request)
	if err != nil {
		response = ErrorResponse(err)
	}
	encoded, err := encode(response)
	if err != nil {
		logger.LogError(ctx, slog.LevelError, err,
			slog.String("method", request.Method()),
			slog.String("path", request.Path()),
		)
		encoded, _ = encode(ErrorResponse(err))
	}
	return encoded
}

func encode(response Response) (EncodedResponse, error) {
	if response.Status == 0 {
		return EncodedResponse{}, apperror.Trace(errMissingStatus)
	}
	if response.Body == nil {
		return EncodedResponse{Status: response.Status, Headers: response.Headers}, nil
	}
	var body bytes.Buffer
	if err := json.NewEncoder(&body).Encode(response.Body); err != nil {
		return EncodedResponse{}, apperror.Trace(err)
	}
	return EncodedResponse{
		Status:  response.Status,
		Headers: response.WithHeader("Content-Type", jsonContentType).Headers,
		Body:    body.Bytes(),
	}, nil
}
