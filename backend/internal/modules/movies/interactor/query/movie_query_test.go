package query_test

import (
	"strings"
	"testing"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/domain"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/interactor/query"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/mocks"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/usecases"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/testcase"
)

type MovieQuerySuite struct {
	suite.Suite
}

func TestMovieQuerySuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(MovieQuerySuite))
}

func (s *MovieQuerySuite) TestGet() {
	type testCase struct {
		movie   *domain.Movie
		wantErr error
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"returns the movie":       {movie: &domain.Movie{}},
		"reports a missing movie": {wantErr: domain.ErrMovieNotFound},
	}, func(t *testing.T, test testCase) {
		id := uuid.New()
		movies := mocks.NewMovieRepository(t)
		movies.EXPECT().Get(mock.Anything, id).Return(test.movie, test.wantErr)

		got, err := query.NewMovieQuery(movies).Get(t.Context(), id)

		require.ErrorIs(t, err, test.wantErr)
		assert.Same(t, test.movie, got)
	})
}

func (s *MovieQuerySuite) TestListBuildsFilter() {
	type testCase struct {
		input usecases.ListMoviesInput
		want  usecases.MovieFilter
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"without filters": {
			input: usecases.ListMoviesInput{Page: 1, PageSize: 20},
			want:  usecases.MovieFilter{Limit: 20, Offset: 0},
		},
		"with every filter": {
			input: usecases.ListMoviesInput{Page: 3, PageSize: 10, Status: "draft", GenreSlug: "drama", Search: " dune "},
			want: usecases.MovieFilter{
				Status:    new(domain.StatusDraft),
				GenreSlug: new(domain.GenreSlug("drama")),
				Search:    new("dune"),
				Limit:     10,
				Offset:    20,
			},
		},
	}, func(t *testing.T, test testCase) {
		wantPage := usecases.MoviePage{Total: 7}
		movies := mocks.NewMovieRepository(t)
		movies.EXPECT().List(mock.Anything, test.want).Return(wantPage, nil)

		got, err := query.NewMovieQuery(movies).List(t.Context(), test.input)

		require.NoError(t, err)
		assert.Equal(t, wantPage, got)
	})
}

func (s *MovieQuerySuite) TestListRejectsInvalidInput() {
	testcase.RunParallel(s.T(), map[string]usecases.ListMoviesInput{
		"page below minimum":      {Page: 0, PageSize: 20},
		"page above maximum":      {Page: 1_000_001, PageSize: 20},
		"page size below minimum": {Page: 1, PageSize: 0},
		"page size above maximum": {Page: 1, PageSize: 101},
		"unknown status":          {Page: 1, PageSize: 20, Status: "x"},
		"malformed genre":         {Page: 1, PageSize: 20, GenreSlug: "Not A Slug"},
		"search too long":         {Page: 1, PageSize: 20, Search: strings.Repeat("a", 201)},
		"search is not UTF-8":     {Page: 1, PageSize: 20, Search: "a\xff"},
	}, func(t *testing.T, input usecases.ListMoviesInput) {
		_, err := query.NewMovieQuery(mocks.NewMovieRepository(t)).List(t.Context(), input)

		require.Error(t, err)
		assert.Equal(t, apperror.KindInvalid, apperror.From(err).Kind)
	})
}
