package command

import "github.com/JoshuaPangaribuan/movieku/internal/modules/movies/usecases"

type Handler struct {
	movies usecases.MovieCommand
}

func NewHandler(movies usecases.MovieCommand) *Handler {
	return &Handler{movies: movies}
}
