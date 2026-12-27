package command

import (
	"context"
	"time"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
)

type refreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required,printascii,max=256"`
}

type refreshResponse struct {
	TokenType   string    `json:"token_type"`
	AccessToken string    `json:"access_token"`
	ExpiresAt   time.Time `json:"expires_at"`
}

func (h *Handler) Refresh(ctx context.Context, request refreshRequest) (httpserver.Response, error) {
	token, err := h.sessions.Refresh(ctx, request.RefreshToken)
	if err != nil {
		return httpserver.Response{}, err
	}
	return httpserver.OK(refreshResponse{
		TokenType:   "Bearer",
		AccessToken: token.Value,
		ExpiresAt:   token.ExpiresAt,
	}).WithHeader("Cache-Control", "no-store"), nil
}
