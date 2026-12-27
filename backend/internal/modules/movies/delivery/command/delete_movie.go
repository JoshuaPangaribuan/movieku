package command

import (
	"context"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/domain"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
)

type deleteMovieRequest struct {
	ID string `path:"id" validate:"required,uuid_rfc4122"`
}

func (h *Handler) DeleteMovie(ctx context.Context, request deleteMovieRequest) (httpserver.Response, error) {
	id, err := domain.ParseMovieID(request.ID)
	if err != nil {
		return httpserver.Response{}, apperror.Trace(err)
	}
	if err := h.movies.Delete(ctx, id); err != nil {
		return httpserver.Response{}, apperror.Trace(err)
	}
	return httpserver.NoContent(), nil
}
