package query

import (
	"context"
	"time"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/domain"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver/middleware"
)

type getCurrentUserRequest struct{}

type getCurrentUserResponse struct {
	ID          string    `json:"id"`
	Email       string    `json:"email"`
	FirstName   string    `json:"first_name"`
	LastName    string    `json:"last_name"`
	PhoneNumber *string   `json:"phone_number"`
	BirthDate   *string   `json:"birth_date"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (h *Handler) GetCurrentUser(ctx context.Context, _ getCurrentUserRequest) (httpserver.Response, error) {
	user, err := h.users.Get(ctx, middleware.UserIDFrom(ctx))
	if err != nil {
		return httpserver.Response{}, err
	}
	return httpserver.OK(newGetCurrentUserResponse(user)), nil
}

func newGetCurrentUserResponse(user domain.User) getCurrentUserResponse {
	response := getCurrentUserResponse{
		ID:        user.ID.String(),
		Email:     string(user.Profile.Email),
		FirstName: string(user.Profile.FirstName),
		LastName:  string(user.Profile.LastName),
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
	if user.Profile.PhoneNumber != nil {
		response.PhoneNumber = new(string(*user.Profile.PhoneNumber))
	}
	if user.Profile.BirthDate != nil {
		response.BirthDate = new(user.Profile.BirthDate.String())
	}
	return response
}
