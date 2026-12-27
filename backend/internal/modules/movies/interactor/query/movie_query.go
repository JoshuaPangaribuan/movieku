package query

import (
	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/usecases"
)

type MovieQuery struct {
	movies usecases.MovieRepository
}

var _ usecases.MovieQuery = (*MovieQuery)(nil)

func NewMovieQuery(movies usecases.MovieRepository) *MovieQuery {
	return &MovieQuery{movies: movies}
}
