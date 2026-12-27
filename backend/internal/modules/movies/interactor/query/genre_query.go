package query

import (
	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/usecases"
)

type GenreQuery struct {
	genres usecases.GenreRepository
}

var _ usecases.GenreQuery = (*GenreQuery)(nil)

func NewGenreQuery(genres usecases.GenreRepository) *GenreQuery {
	return &GenreQuery{genres: genres}
}
