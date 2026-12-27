package repository

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/domain"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/repository/entity"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/usecases"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
)

const accessTokenTemplate = "movieku"

type Sessions struct {
	client    *http.Client
	publicURL *url.URL
}

var _ usecases.SessionRepository = (*Sessions)(nil)

func NewSessions(client *http.Client, publicURL *url.URL) *Sessions {
	return &Sessions{client: client, publicURL: publicURL}
}

func (s *Sessions) Start(ctx context.Context, email domain.Email, password string) (string, error) {
	var flow entity.LoginFlow
	_, err := send(ctx, s.client, http.MethodGet, s.publicURL.JoinPath("self-service/login/api"), "", nil,
		map[int]any{http.StatusOK: &flow})
	if err != nil {
		return "", apperror.Trace(fmt.Errorf("start login: %w", err))
	}

	submitURL := s.publicURL.JoinPath("self-service/login")
	submitURL.RawQuery = url.Values{"flow": {flow.ID}}.Encode()
	var result entity.LoginResult
	var rejected entity.LoginFlow
	status, err := send(ctx, s.client, http.MethodPost, submitURL, "", entity.NewLoginSubmission(email, password),
		map[int]any{http.StatusOK: &result, http.StatusBadRequest: &rejected, http.StatusUnauthorized: nil})
	if err != nil {
		return "", apperror.Trace(fmt.Errorf("submit login: %w", err))
	}
	switch status {
	case http.StatusBadRequest:
		return "", apperror.Trace(rejected.Rejection())
	case http.StatusUnauthorized:
		return "", apperror.Trace(domain.ErrInvalidCredentials)
	default:
		return result.SessionToken, nil
	}
}

func (s *Sessions) IssueAccessToken(ctx context.Context, refreshToken string) (domain.AccessToken, error) {
	target := s.publicURL.JoinPath("sessions/whoami")
	target.RawQuery = url.Values{"tokenize_as": {accessTokenTemplate}}.Encode()
	var session entity.TokenizedSession
	status, err := send(ctx, s.client, http.MethodGet, target, refreshToken, nil,
		map[int]any{http.StatusOK: &session, http.StatusUnauthorized: nil})
	if err != nil {
		return domain.AccessToken{}, apperror.Trace(fmt.Errorf("issue access token: %w", err))
	}
	if status == http.StatusUnauthorized {
		return domain.AccessToken{}, apperror.Trace(domain.ErrSessionEnded)
	}
	token, err := session.AccessToken()
	return token, apperror.Trace(err)
}

func (s *Sessions) End(ctx context.Context, refreshToken string) error {
	_, err := send(ctx, s.client, http.MethodDelete, s.publicURL.JoinPath("self-service/logout/api"), "",
		entity.LogoutSubmission{SessionToken: refreshToken},
		map[int]any{http.StatusNoContent: nil, http.StatusForbidden: nil})
	if err != nil {
		return apperror.Trace(fmt.Errorf("end session: %w", err))
	}
	return nil
}
