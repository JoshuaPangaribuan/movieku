package httphealth

import (
	"context"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
)

type livenessResponse struct {
	Status string `json:"status"`
}

func (h *Handler) Liveness(context.Context, httpserver.Request) (httpserver.Response, error) {
	return httpserver.OK(livenessResponse{Status: statusOK}), nil
}
