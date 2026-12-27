package usecases

import (
	"context"
	"uuid"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/domain"
)

type MovieQuery interface {
	Get(ctx context.Context, id uuid.UUID) (*domain.Movie, error)
	List(ctx context.Context, input ListMoviesInput) (MoviePage, error)
}

type GenreQuery interface {
	List(ctx context.Context) ([]domain.Genre, error)
}

type ListMoviesInput struct {
	Page      int
	PageSize  int
	Status    string
	GenreSlug string
	Search    string
}

type MoviePage struct {
	Movies []*domain.Movie
	Total  int64
}
