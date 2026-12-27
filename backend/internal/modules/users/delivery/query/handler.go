package query

import "github.com/JoshuaPangaribuan/movieku/internal/modules/users/usecases"

type Handler struct {
	users usecases.UserQuery
}

func NewHandler(users usecases.UserQuery) *Handler {
	return &Handler{users: users}
}
