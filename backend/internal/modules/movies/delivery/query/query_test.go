package query_test

import (
	"errors"
	"net/http"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/delivery/query"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/domain"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/mocks"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/usecases"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver/endpointtest"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/validator"
)

const (
	moviesPath = "/api/v1/movies"
	genresPath = "/api/v1/genres"
	movieID    = "0198c0de-0000-7000-8000-000000000001"
	moviePath  = moviesPath + "/" + movieID
)

const duneJSON = `{
	"id": "` + movieID + `", "title": "Dune", "synopsis": "Sand", "duration_minutes": 155,
	"release_date": "2021-10-22", "age_rating": "PG-13", "poster_url": null, "status": "draft",
	"genres": [{"slug": "sci-fi", "name": "Sci-Fi"}],
	"created_at": "2026-12-25T00:00:00Z", "updated_at": "2026-12-25T00:00:00Z"
}`

var (
	id            = uuid.MustParse(movieID)
	invalidID     = endpointtest.ValidationBody(`{"field":"id","message":"must be a UUID"}`)
	notFound      = endpointtest.ErrorBody("MOVIE_NOT_FOUND", "movie not found")
	internalError = endpointtest.ErrorBody("INTERNAL_ERROR", "internal server error")
	sciFi         = domain.Genre{Slug: "sci-fi", Name: "Sci-Fi"}
)

type usecaseMocks struct {
	movies *mocks.MovieQuery
	genres *mocks.GenreQuery
}

type endpointCase = endpointtest.Case[usecaseMocks]

func runEndpointCases(t *testing.T, cases map[string]endpointCase) {
	t.Helper()
	endpointtest.Run(t, cases, func(t *testing.T, router httpserver.Router) usecaseMocks {
		m := usecaseMocks{movies: mocks.NewMovieQuery(t), genres: mocks.NewGenreQuery(t)}
		query.NewHandler(m.movies, m.genres).RegisterRoutes(router, validator.New())
		return m
	})
}

type QuerySuite struct {
	suite.Suite
}

func TestQuerySuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(QuerySuite))
}

func (s *QuerySuite) TestGetMovie() {
	getReturns := func(movie *domain.Movie, err error) func(usecaseMocks) {
		return func(m usecaseMocks) { m.movies.EXPECT().Get(mock.Anything, id).Return(movie, err) }
	}

	runEndpointCases(s.T(), map[string]endpointCase{
		"returns the movie": {
			Method: http.MethodGet, Path: moviePath,
			Prepare:    getReturns(dune(), nil),
			WantStatus: http.StatusOK,
			WantBody:   duneJSON,
		},
		"rejects an invalid id": {
			Method: http.MethodGet, Path: moviesPath + "/42",
			WantStatus: http.StatusBadRequest,
			WantBody:   invalidID,
		},
		"reports a missing movie": {
			Method: http.MethodGet, Path: moviePath,
			Prepare:    getReturns(nil, domain.ErrMovieNotFound),
			WantStatus: http.StatusNotFound,
			WantBody:   notFound,
		},
		"hides the cause of an unexpected failure": {
			Method: http.MethodGet, Path: moviePath,
			Prepare:    getReturns(nil, errors.New("secret database detail")),
			WantStatus: http.StatusInternalServerError,
			WantBody:   internalError,
		},
	})
}

func (s *QuerySuite) TestListMovies() {
	listReturns := func(input usecases.ListMoviesInput, page usecases.MoviePage) func(usecaseMocks) {
		return func(m usecaseMocks) { m.movies.EXPECT().List(mock.Anything, input).Return(page, nil) }
	}

	runEndpointCases(s.T(), map[string]endpointCase{
		"uses defaults and returns an empty list": {
			Method: http.MethodGet, Path: moviesPath,
			Prepare:    listReturns(usecases.ListMoviesInput{Page: 1, PageSize: 20}, usecases.MoviePage{}),
			WantStatus: http.StatusOK,
			WantBody:   `{"data":[],"page":1,"page_size":20,"total":0}`,
		},
		"passes every filter": {
			Method: http.MethodGet, Path: moviesPath + "?page=2&page_size=5&status=draft&genre=sci-fi&q=du",
			Prepare: listReturns(
				usecases.ListMoviesInput{Page: 2, PageSize: 5, Status: "draft", GenreSlug: "sci-fi", Search: "du"},
				usecases.MoviePage{Movies: []*domain.Movie{dune()}, Total: 6},
			),
			WantStatus: http.StatusOK,
			WantBody:   `{"data":[` + duneJSON + `],"page":2,"page_size":5,"total":6}`,
		},
		"rejects values out of range": {
			Method: http.MethodGet, Path: moviesPath + "?page=0&page_size=101",
			WantStatus: http.StatusBadRequest,
			WantBody: endpointtest.ValidationBody(`
				{"field":"page","message":"must be at least 1"},
				{"field":"page_size","message":"must be at most 100"}`,
			),
		},
		"rejects a page that is not a number": {
			Method: http.MethodGet, Path: moviesPath + "?page=x",
			WantStatus: http.StatusBadRequest,
			WantBody:   endpointtest.ErrorBody("INVALID_QUERY_PARAMETER", "page must be an integer"),
		},
	})
}

func (s *QuerySuite) TestListGenres() {
	listReturns := func(genres []domain.Genre, err error) func(usecaseMocks) {
		return func(m usecaseMocks) { m.genres.EXPECT().List(mock.Anything).Return(genres, err) }
	}

	runEndpointCases(s.T(), map[string]endpointCase{
		"returns every genre": {
			Method: http.MethodGet, Path: genresPath,
			Prepare:    listReturns([]domain.Genre{sciFi}, nil),
			WantStatus: http.StatusOK,
			WantBody:   `{"data":[{"slug":"sci-fi","name":"Sci-Fi"}]}`,
		},
		"hides the cause of an unexpected failure": {
			Method: http.MethodGet, Path: genresPath,
			Prepare:    listReturns(nil, errors.New("secret database detail")),
			WantStatus: http.StatusInternalServerError,
			WantBody:   internalError,
		},
	})
}

func dune() *domain.Movie {
	releaseDate, _ := domain.ParseReleaseDate("2021-10-22")
	duration, _ := domain.DurationFromMinutes(155)
	created := time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)
	details := domain.Details{
		Title: "Dune", Synopsis: "Sand", Duration: duration, ReleaseDate: releaseDate,
		AgeRating: "PG-13", Genres: []domain.Genre{sciFi},
	}
	return domain.RestoreMovie(id, details, domain.StatusDraft, created, created)
}
