package command

import (
	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/usecases"
)

type MovieCommand struct {
	movies usecases.MovieRepository
	genres usecases.GenreRepository
}

var _ usecases.MovieCommand = (*MovieCommand)(nil)

func NewMovieCommand(movies usecases.MovieRepository, genres usecases.GenreRepository) *MovieCommand {
	return &MovieCommand{movies: movies, genres: genres}
}
