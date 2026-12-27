package command

import (
	"context"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
)

type logoutRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required,printascii,max=256"`
}

func (h *Handler) Logout(ctx context.Context, request logoutRequest) (httpserver.Response, error) {
	if err := h.sessions.Logout(ctx, request.RefreshToken); err != nil {
		return httpserver.Response{}, err
	}
	return httpserver.NoContent(), nil
}
