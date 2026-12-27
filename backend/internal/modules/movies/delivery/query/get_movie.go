package query

import (
	"context"
	"time"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/domain"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
)

type getMovieRequest struct {
	ID string `path:"id" validate:"required,uuid_rfc4122"`
}

type getMovieResponse struct {
	ID              string            `json:"id"`
	Title           string            `json:"title"`
	Synopsis        string            `json:"synopsis"`
	DurationMinutes int               `json:"duration_minutes"`
	ReleaseDate     string            `json:"release_date"`
	AgeRating       string            `json:"age_rating"`
	PosterURL       *domain.PosterURL `json:"poster_url"`
	Status          string            `json:"status"`
	Genres          []getMovieGenre   `json:"genres"`
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at"`
}

type getMovieGenre struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

func (h *Handler) GetMovie(ctx context.Context, request getMovieRequest) (httpserver.Response, error) {
	id, err := domain.ParseMovieID(request.ID)
	if err != nil {
		return httpserver.Response{}, apperror.Trace(err)
	}
	movie, err := h.movies.Get(ctx, id)
	if err != nil {
		return httpserver.Response{}, apperror.Trace(err)
	}
	return httpserver.OK(newGetMovieResponse(movie)), nil
}

func newGetMovieResponse(movie *domain.Movie) getMovieResponse {
	details := movie.Details()
	genres := make([]getMovieGenre, 0, len(details.Genres))
	for _, genre := range details.Genres {
		genres = append(genres, getMovieGenre{Slug: string(genre.Slug), Name: genre.Name})
	}
	return getMovieResponse{
		ID:              movie.ID().String(),
		Title:           string(details.Title),
		Synopsis:        string(details.Synopsis),
		DurationMinutes: details.Duration.Minutes(),
		ReleaseDate:     details.ReleaseDate.String(),
		AgeRating:       string(details.AgeRating),
		PosterURL:       details.PosterURL,
		Status:          string(movie.Status()),
		Genres:          genres,
		CreatedAt:       movie.CreatedAt(),
		UpdatedAt:       movie.UpdatedAt(),
	}
}
