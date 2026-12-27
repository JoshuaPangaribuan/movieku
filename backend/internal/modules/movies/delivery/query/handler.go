package query

import "github.com/JoshuaPangaribuan/movieku/internal/modules/movies/usecases"

type Handler struct {
	movies usecases.MovieQuery
	genres usecases.GenreQuery
}

func NewHandler(movies usecases.MovieQuery, genres usecases.GenreQuery) *Handler {
	return &Handler{movies: movies, genres: genres}
}
