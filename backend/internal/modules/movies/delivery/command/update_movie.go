package command

import (
	"context"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/domain"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/usecases"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
)

type updateMovieRequest struct {
	ID              string   `json:"-" path:"id" validate:"required,uuid_rfc4122"`
	Title           string   `json:"title" validate:"required,max=200"`
	Synopsis        string   `json:"synopsis" validate:"max=5000"`
	DurationMinutes int      `json:"duration_minutes" validate:"required,min=1,max=1440"`
	ReleaseDate     string   `json:"release_date" validate:"required,datetime=2006-01-02"`
	AgeRating       string   `json:"age_rating" validate:"required"`
	PosterURL       *string  `json:"poster_url" validate:"omitnil,http_url,max=2048"`
	Genres          []string `json:"genres" validate:"required,min=1,unique"`
	Status          string   `json:"status" validate:"required"`
}

func (h *Handler) UpdateMovie(ctx context.Context, request updateMovieRequest) (httpserver.Response, error) {
	id, err := domain.ParseMovieID(request.ID)
	if err != nil {
		return httpserver.Response{}, apperror.Trace(err)
	}
	if err := h.movies.Update(ctx, id, request.toInput()); err != nil {
		return httpserver.Response{}, apperror.Trace(err)
	}
	return httpserver.NoContent(), nil
}

func (r updateMovieRequest) toInput() usecases.UpdateMovieInput {
	return usecases.UpdateMovieInput{
		MovieInput: usecases.MovieInput{
			Title:           r.Title,
			Synopsis:        r.Synopsis,
			DurationMinutes: r.DurationMinutes,
			ReleaseDate:     r.ReleaseDate,
			AgeRating:       r.AgeRating,
			PosterURL:       r.PosterURL,
			GenreSlugs:      r.Genres,
		},
		Status: r.Status,
	}
}
