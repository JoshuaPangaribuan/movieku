package command_test

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/domain"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/interactor/command"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/mocks"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/usecases"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/testcase"
)

var (
	errStorage = errors.New("storage failed")
	drama      = domain.Genre{ID: uuid.New(), Slug: "drama", Name: "Drama"}
)

type MovieCommandSuite struct {
	suite.Suite
}

func TestMovieCommandSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(MovieCommandSuite))
}

func (s *MovieCommandSuite) TestCreate() {
	type testCase struct {
		input   usecases.MovieInput
		prepare func(*repositories)
		wantErr error
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"stores a valid movie": {
			input:   validInput(),
			prepare: func(r *repositories) { r.findGenres(drama); r.createMovie(nil) },
		},
		"rejects an empty title": {
			input:   inputWith(func(i *usecases.MovieInput) { i.Title = "" }),
			wantErr: domain.ErrInvalidTitle,
		},
		"rejects an unstorable synopsis": {
			input:   inputWith(func(i *usecases.MovieInput) { i.Synopsis = "\x00" }),
			wantErr: domain.ErrInvalidSynopsis,
		},
		"rejects a zero duration": {
			input:   inputWith(func(i *usecases.MovieInput) { i.DurationMinutes = 0 }),
			wantErr: domain.ErrInvalidDuration,
		},
		"rejects a missing release date": {
			input:   inputWith(func(i *usecases.MovieInput) { i.ReleaseDate = "" }),
			wantErr: domain.ErrInvalidReleaseDate,
		},
		"rejects an unknown age rating": {
			input:   inputWith(func(i *usecases.MovieInput) { i.AgeRating = "X" }),
			wantErr: domain.ErrInvalidAgeRating,
		},
		"rejects a non-web poster": {
			input:   inputWith(func(i *usecases.MovieInput) { i.PosterURL = new("ftp://example.com") }),
			wantErr: domain.ErrInvalidPosterURL,
		},
		"rejects missing genres": {
			input:   inputWith(func(i *usecases.MovieInput) { i.GenreSlugs = nil }),
			wantErr: domain.ErrInvalidGenres,
		},
		"rejects a genre that does not exist": {
			input:   validInput(),
			prepare: func(r *repositories) { r.findGenres() },
			wantErr: domain.ErrGenreNotFound,
		},
		"reports a storage failure": {
			input:   validInput(),
			prepare: func(r *repositories) { r.findGenres(drama); r.createMovie(errStorage) },
			wantErr: errStorage,
		},
	}, func(t *testing.T, test testCase) {
		repos := newRepositories(t, test.prepare)

		id, err := repos.command().Create(t.Context(), test.input)

		require.ErrorIs(t, err, test.wantErr)
		if test.wantErr == nil {
			assert.Equal(t, repos.created.ID(), id)
			assert.Equal(t, domain.Title("Dune"), repos.created.Details().Title)
			assert.Equal(t, domain.StatusDraft, repos.created.Status())
		}
	})
}

func (s *MovieCommandSuite) TestUpdate() {
	type testCase struct {
		status     string
		prepare    func(*repositories)
		wantErr    error
		wantTitle  domain.Title
		wantStatus domain.Status
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"applies an allowed status change": {
			status:     "now_showing",
			prepare:    func(r *repositories) { r.findGenres(drama); r.updateExisting() },
			wantTitle:  "Dune",
			wantStatus: domain.StatusNowShowing,
		},
		"leaves the movie unchanged on a forbidden status change": {
			status:     "ended",
			prepare:    func(r *repositories) { r.findGenres(drama); r.updateExisting() },
			wantErr:    domain.ErrInvalidStatusTransition,
			wantTitle:  "Old title",
			wantStatus: domain.StatusDraft,
		},
		"rejects an unknown status": {
			status:     "unknown",
			wantErr:    domain.ErrInvalidStatus,
			wantTitle:  "Old title",
			wantStatus: domain.StatusDraft,
		},
	}, func(t *testing.T, test testCase) {
		repos := newRepositories(t, test.prepare)
		input := usecases.UpdateMovieInput{MovieInput: validInput(), Status: test.status}

		err := repos.command().Update(t.Context(), repos.existing.ID(), input)

		require.ErrorIs(t, err, test.wantErr)
		assert.Equal(t, test.wantTitle, repos.existing.Details().Title)
		assert.Equal(t, test.wantStatus, repos.existing.Status())
	})
}

func (s *MovieCommandSuite) TestDelete() {
	type testCase struct {
		repositoryErr error
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"deletes a movie":         {repositoryErr: nil},
		"reports a missing movie": {repositoryErr: domain.ErrMovieNotFound},
	}, func(t *testing.T, test testCase) {
		repos := newRepositories(t, nil)
		repos.movies.EXPECT().Delete(mock.Anything, repos.existing.ID()).Return(test.repositoryErr)

		err := repos.command().Delete(t.Context(), repos.existing.ID())

		require.ErrorIs(t, err, test.repositoryErr)
	})
}

type repositories struct {
	movies   *mocks.MovieRepository
	genres   *mocks.GenreRepository
	existing *domain.Movie
	created  *domain.Movie
}

func newRepositories(t *testing.T, prepare func(*repositories)) *repositories {
	t.Helper()
	existing, err := domain.NewMovie(domain.Details{Title: "Old title", Genres: []domain.Genre{drama}}, time.Now())
	require.NoError(t, err)

	r := &repositories{
		movies:   mocks.NewMovieRepository(t),
		genres:   mocks.NewGenreRepository(t),
		existing: existing,
	}
	if prepare != nil {
		prepare(r)
	}
	return r
}

func (r *repositories) command() *command.MovieCommand {
	return command.NewMovieCommand(r.movies, r.genres)
}

func (r *repositories) findGenres(found ...domain.Genre) {
	r.genres.EXPECT().FindBySlugs(mock.Anything, []domain.GenreSlug{"drama"}).Return(found, nil)
}

func (r *repositories) createMovie(result error) {
	r.movies.EXPECT().Create(mock.Anything, mock.Anything).
		Run(func(_ context.Context, movie *domain.Movie) { r.created = movie }).
		Return(result)
}

func (r *repositories) updateExisting() {
	r.movies.EXPECT().Update(mock.Anything, r.existing.ID(), mock.Anything).
		RunAndReturn(func(_ context.Context, _ uuid.UUID, change func(*domain.Movie) error) error {
			return change(r.existing)
		})
}

func validInput() usecases.MovieInput {
	return usecases.MovieInput{
		Title:           " Dune ",
		DurationMinutes: 155,
		ReleaseDate:     "2021-10-22",
		AgeRating:       "PG-13",
		GenreSlugs:      []string{"drama"},
	}
}

func inputWith(change func(*usecases.MovieInput)) usecases.MovieInput {
	input := validInput()
	change(&input)
	return input
}
