package usecases

import (
	"context"
	"uuid"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/domain"
)

type MovieRepository interface {
	Create(ctx context.Context, movie *domain.Movie) error
	Get(ctx context.Context, id uuid.UUID) (*domain.Movie, error)
	List(ctx context.Context, filter MovieFilter) (MoviePage, error)
	Update(ctx context.Context, id uuid.UUID, change func(*domain.Movie) error) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type GenreRepository interface {
	List(ctx context.Context) ([]domain.Genre, error)
	FindBySlugs(ctx context.Context, slugs []domain.GenreSlug) ([]domain.Genre, error)
}

type MovieFilter struct {
	Status    *domain.Status
	GenreSlug *domain.GenreSlug
	Search    *string
	Limit     int64
	Offset    int64
}
