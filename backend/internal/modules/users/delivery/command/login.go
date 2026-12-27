package command

import (
	"context"
	"time"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/usecases"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
)

type loginRequest struct {
	Email    string `json:"email" validate:"required,email,max=254"`
	Password string `json:"password" validate:"required,max=72"`
}

type loginResponse struct {
	TokenType    string    `json:"token_type"`
	AccessToken  string    `json:"access_token"`
	ExpiresAt    time.Time `json:"expires_at"`
	RefreshToken string    `json:"refresh_token"`
}

func (h *Handler) Login(ctx context.Context, request loginRequest) (httpserver.Response, error) {
	session, err := h.sessions.Login(ctx, usecases.LoginInput{Email: request.Email, Password: request.Password})
	if err != nil {
		return httpserver.Response{}, err
	}
	return httpserver.OK(loginResponse{
		TokenType:    "Bearer",
		AccessToken:  session.AccessToken.Value,
		ExpiresAt:    session.AccessToken.ExpiresAt,
		RefreshToken: session.RefreshToken,
	}).WithHeader("Cache-Control", "no-store"), nil
}
