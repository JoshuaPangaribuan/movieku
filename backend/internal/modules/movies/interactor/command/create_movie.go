package command

import (
	"context"
	"time"
	"uuid"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/domain"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/usecases"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
)

func (c *MovieCommand) Create(ctx context.Context, input usecases.MovieInput) (uuid.UUID, error) {
	details, err := c.detailsFrom(ctx, input)
	if err != nil {
		return uuid.UUID{}, err
	}

	movie, err := domain.NewMovie(details, time.Now())
	if err != nil {
		return uuid.UUID{}, apperror.Trace(err)
	}
	if err := c.movies.Create(ctx, movie); err != nil {
		return uuid.UUID{}, err
	}
	return movie.ID(), nil
}
