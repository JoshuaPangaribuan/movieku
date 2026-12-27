package command

import (
	"context"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/usecases"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
)

type registerUserRequest struct {
	Email       string  `json:"email" validate:"required,email,max=254"`
	Password    string  `json:"password" validate:"required,min=8,max=72"`
	FirstName   string  `json:"first_name" validate:"required,max=100"`
	LastName    string  `json:"last_name" validate:"required,max=100"`
	PhoneNumber *string `json:"phone_number" validate:"omitnil,e164"`
	BirthDate   *string `json:"birth_date" validate:"omitnil,datetime=2006-01-02"`
}

type registerUserResponse struct {
	ID string `json:"id"`
}

func (h *Handler) RegisterUser(ctx context.Context, request registerUserRequest) (httpserver.Response, error) {
	id, err := h.users.Register(ctx, request.toInput())
	if err != nil {
		return httpserver.Response{}, err
	}
	return httpserver.Created("/api/v1/users/me", registerUserResponse{ID: id.String()}), nil
}

func (r registerUserRequest) toInput() usecases.RegisterInput {
	return usecases.RegisterInput{
		Email:       r.Email,
		Password:    r.Password,
		FirstName:   r.FirstName,
		LastName:    r.LastName,
		PhoneNumber: r.PhoneNumber,
		BirthDate:   r.BirthDate,
	}
}
