package query

import (
	"context"
	"uuid"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/domain"
)

func (q *MovieQuery) Get(ctx context.Context, id uuid.UUID) (*domain.Movie, error) {
	return q.movies.Get(ctx, id)
}
