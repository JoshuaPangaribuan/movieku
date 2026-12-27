package command

import "github.com/JoshuaPangaribuan/movieku/internal/modules/users/usecases"

type SessionCommand struct {
	sessions usecases.SessionRepository
}

var _ usecases.SessionCommand = (*SessionCommand)(nil)

func NewSessionCommand(sessions usecases.SessionRepository) *SessionCommand {
	return &SessionCommand{sessions: sessions}
}
