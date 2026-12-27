package command

import (
	"context"
	"time"
	"uuid"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/domain"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/usecases"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
)

func (c *MovieCommand) Update(ctx context.Context, id uuid.UUID, input usecases.UpdateMovieInput) error {
	status, err := domain.ParseStatus(input.Status)
	if err != nil {
		return apperror.Trace(err)
	}
	details, err := c.detailsFrom(ctx, input.MovieInput)
	if err != nil {
		return err
	}

	return c.movies.Update(ctx, id, func(movie *domain.Movie) error {
		return apperror.Trace(movie.Revise(details, status, time.Now()))
	})
}
