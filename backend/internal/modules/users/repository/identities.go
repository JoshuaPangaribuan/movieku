package repository

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"uuid"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/domain"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/repository/entity"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/usecases"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
)

type Identities struct {
	client    *http.Client
	publicURL *url.URL
	adminURL  *url.URL
}

var _ usecases.UserRepository = (*Identities)(nil)

func NewIdentities(client *http.Client, publicURL, adminURL *url.URL) *Identities {
	return &Identities{client: client, publicURL: publicURL, adminURL: adminURL}
}

func (i *Identities) Register(ctx context.Context, profile domain.Profile, password string) (uuid.UUID, error) {
	var flow entity.RegistrationFlow
	_, err := send(ctx, i.client, http.MethodGet, i.publicURL.JoinPath("self-service/registration/api"), "", nil,
		map[int]any{http.StatusOK: &flow})
	if err != nil {
		return uuid.UUID{}, apperror.Trace(fmt.Errorf("start registration: %w", err))
	}

	submitURL := i.publicURL.JoinPath("self-service/registration")
	submitURL.RawQuery = url.Values{"flow": {flow.ID}}.Encode()
	var result entity.RegistrationResult
	var rejected entity.RegistrationFlow
	status, err := send(ctx, i.client, http.MethodPost, submitURL, "", entity.NewRegistrationSubmission(profile, password),
		map[int]any{
			http.StatusOK:         &result,
			http.StatusBadRequest: &rejected})
	if err != nil {
		return uuid.UUID{}, apperror.Trace(fmt.Errorf("submit registration: %w", err))
	}
	if status == http.StatusBadRequest {
		return uuid.UUID{}, apperror.Trace(rejected.Rejection())
	}
	id, err := result.Identity.UserID()
	return id, apperror.Trace(err)
}

func (i *Identities) Get(ctx context.Context, id uuid.UUID) (domain.User, error) {
	var identity entity.Identity
	status, err := send(ctx, i.client, http.MethodGet, i.adminURL.JoinPath("admin/identities", id.String()), "", nil,
		map[int]any{http.StatusOK: &identity, http.StatusNotFound: nil})
	if err != nil {
		return domain.User{}, apperror.Trace(fmt.Errorf("get identity: %w", err))
	}
	if status == http.StatusNotFound {
		return domain.User{}, apperror.Trace(domain.ErrUserNotFound)
	}
	user, err := identity.User()
	return user, apperror.Trace(err)
}
