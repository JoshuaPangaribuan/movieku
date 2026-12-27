package domain_test

import (
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/domain"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/testcase"
)

var (
	createdAt = time.Date(2026, 12, 25, 10, 0, 0, 123456789, time.UTC)
	revisedAt = createdAt.Add(time.Hour)
	drama     = domain.Genre{ID: uuid.New(), Slug: "drama", Name: "Drama"}
)

type MovieSuite struct {
	suite.Suite
}

func TestMovieSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(MovieSuite))
}

func (s *MovieSuite) TestNewMovie() {
	type testCase struct {
		genres  []domain.Genre
		wantErr error
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"starts as a draft": {genres: []domain.Genre{drama}},
		"requires a genre":  {genres: nil, wantErr: domain.ErrInvalidGenres},
	}, func(t *testing.T, test testCase) {
		movie, err := domain.NewMovie(domain.Details{Title: "Dune", Genres: test.genres}, createdAt)

		require.ErrorIs(t, err, test.wantErr)
		if test.wantErr == nil {
			assert.Equal(t, domain.StatusDraft, movie.Status())
			assert.Equal(t, createdAt.Truncate(time.Microsecond), movie.CreatedAt())
			assert.Equal(t, movie.CreatedAt(), movie.UpdatedAt())
		}
	})
}

func (s *MovieSuite) TestRevise() {
	type testCase struct {
		genres        []domain.Genre
		status        domain.Status
		wantErr       error
		wantTitle     domain.Title
		wantStatus    domain.Status
		wantUpdatedAt time.Time
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"applies the revision": {
			genres:        []domain.Genre{drama},
			status:        domain.StatusComingSoon,
			wantTitle:     "Dune: Part Two",
			wantStatus:    domain.StatusComingSoon,
			wantUpdatedAt: revisedAt,
		},
		"changes nothing on a forbidden status": {
			genres:        []domain.Genre{drama},
			status:        domain.StatusEnded,
			wantErr:       domain.ErrInvalidStatusTransition,
			wantTitle:     "Dune",
			wantStatus:    domain.StatusDraft,
			wantUpdatedAt: createdAt,
		},
		"changes nothing without genres": {
			genres:        nil,
			status:        domain.StatusComingSoon,
			wantErr:       domain.ErrInvalidGenres,
			wantTitle:     "Dune",
			wantStatus:    domain.StatusDraft,
			wantUpdatedAt: createdAt,
		},
	}, func(t *testing.T, test testCase) {
		movie, err := domain.NewMovie(domain.Details{Title: "Dune", Genres: []domain.Genre{drama}}, createdAt)
		require.NoError(t, err)

		err = movie.Revise(domain.Details{Title: "Dune: Part Two", Genres: test.genres}, test.status, revisedAt)

		require.ErrorIs(t, err, test.wantErr)
		assert.Equal(t, test.wantTitle, movie.Details().Title)
		assert.Equal(t, test.wantStatus, movie.Status())
		assert.Equal(t, test.wantUpdatedAt.Truncate(time.Microsecond), movie.UpdatedAt())
	})
}

func (s *MovieSuite) TestStatusCanMoveTo() {
	type testCase struct {
		from    domain.Status
		allowed []domain.Status
	}
	everyStatus := []domain.Status{
		domain.StatusDraft, domain.StatusComingSoon, domain.StatusNowShowing, domain.StatusEnded,
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"from draft": {
			from:    domain.StatusDraft,
			allowed: []domain.Status{domain.StatusDraft, domain.StatusComingSoon, domain.StatusNowShowing},
		},
		"from coming soon": {
			from:    domain.StatusComingSoon,
			allowed: []domain.Status{domain.StatusDraft, domain.StatusComingSoon, domain.StatusNowShowing},
		},
		"from now showing": {
			from:    domain.StatusNowShowing,
			allowed: []domain.Status{domain.StatusNowShowing, domain.StatusEnded},
		},
		"from ended": {
			from:    domain.StatusEnded,
			allowed: []domain.Status{domain.StatusNowShowing, domain.StatusEnded},
		},
	}, func(t *testing.T, test testCase) {
		var got []domain.Status
		for _, next := range everyStatus {
			if test.from.CanMoveTo(next) {
				got = append(got, next)
			}
		}
		assert.Equal(t, test.allowed, got)
	})
}
