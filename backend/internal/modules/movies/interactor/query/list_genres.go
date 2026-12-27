package query

import (
	"context"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/domain"
)

func (q *GenreQuery) List(ctx context.Context) ([]domain.Genre, error) {
	return q.genres.List(ctx)
}
