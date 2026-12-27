package command

import (
	"context"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/usecases"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
)

type createMovieRequest struct {
	Title           string   `json:"title" validate:"required,max=200"`
	Synopsis        string   `json:"synopsis" validate:"max=5000"`
	DurationMinutes int      `json:"duration_minutes" validate:"required,min=1,max=1440"`
	ReleaseDate     string   `json:"release_date" validate:"required,datetime=2006-01-02"`
	AgeRating       string   `json:"age_rating" validate:"required"`
	PosterURL       *string  `json:"poster_url" validate:"omitnil,http_url,max=2048"`
	Genres          []string `json:"genres" validate:"required,min=1,unique"`
}

type createMovieResponse struct {
	ID string `json:"id"`
}

func (h *Handler) CreateMovie(ctx context.Context, request createMovieRequest) (httpserver.Response, error) {
	id, err := h.movies.Create(ctx, request.toInput())
	if err != nil {
		return httpserver.Response{}, err
	}
	return httpserver.Created("/api/v1/movies/"+id.String(), createMovieResponse{ID: id.String()}), nil
}

func (r createMovieRequest) toInput() usecases.MovieInput {
	return usecases.MovieInput{
		Title:           r.Title,
		Synopsis:        r.Synopsis,
		DurationMinutes: r.DurationMinutes,
		ReleaseDate:     r.ReleaseDate,
		AgeRating:       r.AgeRating,
		PosterURL:       r.PosterURL,
		GenreSlugs:      r.Genres,
	}
}
