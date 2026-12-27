package query

import "github.com/JoshuaPangaribuan/movieku/internal/modules/users/usecases"

type UserQuery struct {
	users usecases.UserRepository
}

var _ usecases.UserQuery = (*UserQuery)(nil)

func NewUserQuery(users usecases.UserRepository) *UserQuery {
	return &UserQuery{users: users}
}
