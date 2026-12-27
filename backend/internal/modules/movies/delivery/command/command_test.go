package command_test

import (
	"net/http"
	"testing"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/delivery/command"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/domain"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/mocks"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/usecases"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver/endpointtest"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/validator"
)

const (
	moviesPath = "/api/v1/movies"
	movieID    = "0198c0de-0000-7000-8000-000000000001"
	moviePath  = moviesPath + "/" + movieID

	createBody = `{
		"title": "Dune", "synopsis": "Sand", "duration_minutes": 155, "release_date": "2021-10-22",
		"age_rating": "PG-13", "poster_url": null, "genres": ["sci-fi"]
	}`
	updateBody = `{
		"title": "Dune", "synopsis": "Sand", "duration_minutes": 155, "release_date": "2021-10-22",
		"age_rating": "PG-13", "poster_url": null, "genres": ["sci-fi"], "status": "now_showing"
	}`
)

var (
	id = uuid.MustParse(movieID)

	malformedBody = endpointtest.ErrorBody("INVALID_REQUEST_BODY", "request body must be a single JSON object with known fields and correct types")
	invalidID     = endpointtest.ValidationBody(`{"field":"id","message":"must be a UUID"}`)
	notFound      = endpointtest.ErrorBody("MOVIE_NOT_FOUND", "movie not found")

	duneInput = usecases.MovieInput{
		Title: "Dune", Synopsis: "Sand", DurationMinutes: 155, ReleaseDate: "2021-10-22",
		AgeRating: "PG-13", GenreSlugs: []string{"sci-fi"},
	}
	duneUpdate = usecases.UpdateMovieInput{MovieInput: duneInput, Status: "now_showing"}
)

type endpointCase = endpointtest.Case[*mocks.MovieCommand]

func runEndpointCases(t *testing.T, cases map[string]endpointCase) {
	t.Helper()
	endpointtest.Run(t, cases, func(t *testing.T, router httpserver.Router) *mocks.MovieCommand {
		movies := mocks.NewMovieCommand(t)
		command.NewHandler(movies).RegisterRoutes(router, validator.New())
		return movies
	})
}

type CommandSuite struct {
	suite.Suite
}

func TestCommandSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(CommandSuite))
}

func (s *CommandSuite) TestCreateMovie() {
	createReturns := func(id uuid.UUID, err error) func(*mocks.MovieCommand) {
		return func(m *mocks.MovieCommand) { m.EXPECT().Create(mock.Anything, duneInput).Return(id, err) }
	}

	runEndpointCases(s.T(), map[string]endpointCase{
		"returns the new id and location": {
			Method: http.MethodPost, Path: moviesPath, Body: createBody,
			Prepare:      createReturns(id, nil),
			WantStatus:   http.StatusCreated,
			WantBody:     `{"id":"` + movieID + `"}`,
			WantLocation: moviePath,
		},
		"rejects malformed JSON": {
			Method: http.MethodPost, Path: moviesPath, Body: `{`,
			WantStatus: http.StatusBadRequest,
			WantBody:   malformedBody,
		},
		"reports every invalid field at once": {
			Method: http.MethodPost, Path: moviesPath, Body: `{"duration_minutes": 1441, "release_date": "2021-02-30", "age_rating": "G", "poster_url": "", "genres": ["drama", "drama"]}`,
			WantStatus: http.StatusBadRequest,
			WantBody: endpointtest.ValidationBody(`
				{"field":"title","message":"is required"},
				{"field":"duration_minutes","message":"must be at most 1440"},
				{"field":"release_date","message":"must be a date formatted as YYYY-MM-DD"},
				{"field":"poster_url","message":"must be an http or https URL"},
				{"field":"genres","message":"must not contain duplicates"}`,
			),
		},
		"does not accept a status": {
			Method: http.MethodPost, Path: moviesPath, Body: updateBody,
			WantStatus: http.StatusBadRequest,
			WantBody:   malformedBody,
		},
		"reports a duplicate": {
			Method: http.MethodPost, Path: moviesPath, Body: createBody,
			Prepare:    createReturns(uuid.UUID{}, domain.ErrMovieAlreadyExists),
			WantStatus: http.StatusConflict,
			WantBody:   endpointtest.ErrorBody("MOVIE_ALREADY_EXISTS", "a movie with this title and release date already exists"),
		},
	})
}

func (s *CommandSuite) TestUpdateMovie() {
	updateReturns := func(err error) func(*mocks.MovieCommand) {
		return func(m *mocks.MovieCommand) { m.EXPECT().Update(mock.Anything, id, duneUpdate).Return(err) }
	}

	runEndpointCases(s.T(), map[string]endpointCase{
		"returns no content": {
			Method: http.MethodPut, Path: moviePath, Body: updateBody,
			Prepare:    updateReturns(nil),
			WantStatus: http.StatusNoContent,
		},
		"rejects an invalid id": {
			Method: http.MethodPut, Path: moviesPath + "/42", Body: updateBody,
			WantStatus: http.StatusBadRequest,
			WantBody:   invalidID,
		},
		"rejects malformed JSON": {
			Method: http.MethodPut, Path: moviePath, Body: `{`,
			WantStatus: http.StatusBadRequest,
			WantBody:   malformedBody,
		},
		"requires a status": {
			Method: http.MethodPut, Path: moviePath, Body: createBody,
			WantStatus: http.StatusBadRequest,
			WantBody:   endpointtest.ValidationBody(`{"field":"status","message":"is required"}`),
		},
		"reports a forbidden status change": {
			Method: http.MethodPut, Path: moviePath, Body: updateBody,
			Prepare:    updateReturns(domain.ErrInvalidStatusTransition),
			WantStatus: http.StatusConflict,
			WantBody:   endpointtest.ErrorBody("MOVIE_INVALID_STATUS_TRANSITION", "movie cannot move to the requested status"),
		},
	})
}

func (s *CommandSuite) TestDeleteMovie() {
	deleteReturns := func(err error) func(*mocks.MovieCommand) {
		return func(m *mocks.MovieCommand) { m.EXPECT().Delete(mock.Anything, id).Return(err) }
	}

	runEndpointCases(s.T(), map[string]endpointCase{
		"returns no content": {
			Method: http.MethodDelete, Path: moviePath,
			Prepare:    deleteReturns(nil),
			WantStatus: http.StatusNoContent,
		},
		"rejects an invalid id": {
			Method: http.MethodDelete, Path: moviesPath + "/42",
			WantStatus: http.StatusBadRequest,
			WantBody:   invalidID,
		},
		"reports a missing movie": {
			Method: http.MethodDelete, Path: moviePath,
			Prepare:    deleteReturns(domain.ErrMovieNotFound),
			WantStatus: http.StatusNotFound,
			WantBody:   notFound,
		},
	})
}
