package command

import "github.com/JoshuaPangaribuan/movieku/internal/modules/users/usecases"

type Handler struct {
	users    usecases.UserCommand
	sessions usecases.SessionCommand
}

func NewHandler(users usecases.UserCommand, sessions usecases.SessionCommand) *Handler {
	return &Handler{users: users, sessions: sessions}
}
