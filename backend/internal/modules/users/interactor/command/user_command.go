package command

import "github.com/JoshuaPangaribuan/movieku/internal/modules/users/usecases"

type UserCommand struct {
	users usecases.UserRepository
}

var _ usecases.UserCommand = (*UserCommand)(nil)

func NewUserCommand(users usecases.UserRepository) *UserCommand {
	return &UserCommand{users: users}
}
