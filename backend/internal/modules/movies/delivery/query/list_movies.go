package query

import (
	"context"
	"time"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/domain"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/usecases"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
)

type listMoviesRequest struct {
	Page     int    `query:"page" default:"1" validate:"min=1,max=1000000"`
	PageSize int    `query:"page_size" default:"20" validate:"min=1,max=100"`
	Status   string `query:"status"`
	Genre    string `query:"genre"`
	Search   string `query:"q" validate:"max=200"`
}

type listMoviesResponse struct {
	Data     []listMoviesItem `json:"data"`
	Page     int              `json:"page"`
	PageSize int              `json:"page_size"`
	Total    int64            `json:"total"`
}

type listMoviesItem struct {
	ID              string            `json:"id"`
	Title           string            `json:"title"`
	Synopsis        string            `json:"synopsis"`
	DurationMinutes int               `json:"duration_minutes"`
	ReleaseDate     string            `json:"release_date"`
	AgeRating       string            `json:"age_rating"`
	PosterURL       *domain.PosterURL `json:"poster_url"`
	Status          string            `json:"status"`
	Genres          []listMoviesGenre `json:"genres"`
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at"`
}

type listMoviesGenre struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

func (h *Handler) ListMovies(ctx context.Context, request listMoviesRequest) (httpserver.Response, error) {
	page, err := h.movies.List(ctx, request.toInput())
	if err != nil {
		return httpserver.Response{}, err
	}
	return httpserver.OK(newListMoviesResponse(request, page)), nil
}

func (r listMoviesRequest) toInput() usecases.ListMoviesInput {
	return usecases.ListMoviesInput{
		Page:      r.Page,
		PageSize:  r.PageSize,
		Status:    r.Status,
		GenreSlug: r.Genre,
		Search:    r.Search,
	}
}

func newListMoviesResponse(request listMoviesRequest, page usecases.MoviePage) listMoviesResponse {
	items := make([]listMoviesItem, 0, len(page.Movies))
	for _, movie := range page.Movies {
		items = append(items, newListMoviesItem(movie))
	}
	return listMoviesResponse{Data: items, Page: request.Page, PageSize: request.PageSize, Total: page.Total}
}

func newListMoviesItem(movie *domain.Movie) listMoviesItem {
	details := movie.Details()
	genres := make([]listMoviesGenre, 0, len(details.Genres))
	for _, genre := range details.Genres {
		genres = append(genres, listMoviesGenre{Slug: string(genre.Slug), Name: genre.Name})
	}
	return listMoviesItem{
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
