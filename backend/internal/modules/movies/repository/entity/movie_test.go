package entity_test

import (
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/domain"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/repository/entity"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/sql"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/testcase"
)

var (
	drama = domain.Genre{ID: uuid.New(), Slug: "drama", Name: "Drama"}
	war   = domain.Genre{ID: uuid.New(), Slug: "war", Name: "War"}
)

type MovieSuite struct {
	suite.Suite
}

func TestMovieSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(MovieSuite))
}

func (s *MovieSuite) TestMovieSurvivesTheTripToSQLAndBack() {
	type testCase struct {
		posterURL *domain.PosterURL
		genres    []domain.Genre
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"with a poster and genres": {
			posterURL: new(domain.PosterURL("https://example.com/poster.jpg")),
			genres:    []domain.Genre{drama, war},
		},
		"without a poster": {genres: []domain.Genre{drama}},
	}, func(t *testing.T, test testCase) {
		movie := newMovie(t, test.posterURL, test.genres...)

		got, err := entity.MoviesFromRows([]sql.Movie{rowOf(movie)}, genreRowsOf(movie))

		require.NoError(t, err)
		assert.Equal(t, []*domain.Movie{movie}, got)
	})
}

func (s *MovieSuite) TestEachMovieGetsItsOwnGenres() {
	first, second := newMovie(s.T(), nil, drama), newMovie(s.T(), nil, war)
	genreRows := append(genreRowsOf(second), genreRowsOf(first)...)

	got, err := entity.MoviesFromRows([]sql.Movie{rowOf(first), rowOf(second)}, genreRows)

	s.Require().NoError(err)
	s.Equal([]*domain.Movie{first, second}, got)
}

func (s *MovieSuite) TestInvalidStoredDurationIsReported() {
	row := rowOf(newMovie(s.T(), nil, drama))
	row.DurationMinutes = 0

	_, err := entity.MoviesFromRows([]sql.Movie{row}, nil)

	s.ErrorContains(err, "0 duration minutes")
}

func newMovie(t *testing.T, posterURL *domain.PosterURL, genres ...domain.Genre) *domain.Movie {
	t.Helper()
	duration, err := domain.DurationFromMinutes(155)
	require.NoError(t, err)
	releaseDate, err := domain.ParseReleaseDate("2021-10-22")
	require.NoError(t, err)
	created := time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)
	return domain.RestoreMovie(uuid.New(), domain.Details{
		Title: "Dune", Synopsis: "Sand", Duration: duration, ReleaseDate: releaseDate,
		AgeRating: "PG-13", PosterURL: posterURL, Genres: genres,
	}, domain.StatusNowShowing, created, created.Add(time.Hour))
}

func rowOf(movie *domain.Movie) sql.Movie {
	return sql.Movie(entity.CreateMovieParams(movie))
}

func genreRowsOf(movie *domain.Movie) []sql.ListGenresOfMoviesRow {
	var rows []sql.ListGenresOfMoviesRow
	for _, genre := range movie.Details().Genres {
		rows = append(rows, sql.ListGenresOfMoviesRow{
			MovieID: entity.UUID(movie.ID()), ID: entity.UUID(genre.ID), Slug: string(genre.Slug), Name: genre.Name,
		})
	}
	return rows
}
