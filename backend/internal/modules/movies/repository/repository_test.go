package repository_test

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/domain"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/repository"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/usecases"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
)

func openTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	pool, err := pgxpool.New(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func newMovie(t *testing.T, pool *pgxpool.Pool, title, date string, slugs ...domain.GenreSlug) *domain.Movie {
	t.Helper()
	genres, err := repository.NewGenres(pool, pool).FindBySlugs(t.Context(), slugs)
	if err != nil || len(genres) != len(slugs) {
		t.Fatalf("genres = %v, %v", genres, err)
	}
	releaseDate, err := domain.ParseReleaseDate(date)
	if err != nil {
		t.Fatal(err)
	}
	duration, _ := domain.DurationFromMinutes(155)
	poster := domain.PosterURL("https://example.com/poster.jpg")
	movie, err := domain.NewMovie(domain.Details{
		Title: domain.Title(title), Synopsis: "Sand", Duration: duration, ReleaseDate: releaseDate,
		AgeRating: "PG-13", PosterURL: &poster, Genres: genres,
	}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return movie
}

func create(t *testing.T, pool *pgxpool.Pool, movie *domain.Movie) {
	t.Helper()
	if err := repository.NewMovies(pool, pool).Create(t.Context(), movie); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, err := pool.Exec(context.Background(), "DELETE FROM movies WHERE id = $1", movie.ID().String())
		if err != nil {
			t.Errorf("clean up movie: %v", err)
		}
	})
}

func uniqueTitle() string { return "Test " + uuid.New().String() }

func TestCreatedMovieIsReadBackUnchanged(t *testing.T) {
	pool := openTestPool(t)
	movie := newMovie(t, pool, uniqueTitle(), "2021-10-22", "sci-fi", "adventure")
	create(t, pool, movie)

	got, err := repository.NewMovies(pool, pool).Get(t.Context(), movie.ID())
	if err != nil {
		t.Fatal(err)
	}
	want, have := movie.Details(), got.Details()
	if have.Title != want.Title || have.Synopsis != want.Synopsis || have.Duration != want.Duration ||
		have.ReleaseDate != want.ReleaseDate || have.AgeRating != want.AgeRating || *have.PosterURL != *want.PosterURL {
		t.Errorf("details = %+v, want %+v", have, want)
	}
	if len(have.Genres) != 2 || have.Genres[0].Slug != "adventure" || have.Genres[1].Slug != "sci-fi" {
		t.Errorf("genres = %v", have.Genres)
	}
	if got.Status() != domain.StatusDraft || !got.CreatedAt().Equal(movie.CreatedAt()) || !got.UpdatedAt().Equal(movie.UpdatedAt()) {
		t.Errorf("status, timestamps = %s, %s, %s", got.Status(), got.CreatedAt(), got.UpdatedAt())
	}
}

func TestDuplicateTitleAndDateIsRejected(t *testing.T) {
	pool := openTestPool(t)
	title := uniqueTitle()
	create(t, pool, newMovie(t, pool, title, "2021-10-22", "drama"))
	create(t, pool, newMovie(t, pool, title, "2022-10-22", "drama"))

	err := repository.NewMovies(pool, pool).Create(t.Context(), newMovie(t, pool, title, "2021-10-22", "drama"))
	if err == nil || apperror.From(err).Code != domain.ErrMovieAlreadyExists.Code {
		t.Errorf("error = %v", err)
	}
}

func TestFailedCreateLeavesNothingBehind(t *testing.T) {
	pool := openTestPool(t)
	movie := newMovie(t, pool, uniqueTitle(), "2021-10-22", "drama")
	details := movie.Details()
	details.Genres = []domain.Genre{{ID: uuid.New(), Slug: "ghost", Name: "Ghost"}}
	broken := domain.RestoreMovie(movie.ID(), details, movie.Status(), movie.CreatedAt(), movie.UpdatedAt())
	movies := repository.NewMovies(pool, pool)

	if err := movies.Create(t.Context(), broken); err == nil {
		t.Fatal("error = nil")
	}
	if _, err := movies.Get(t.Context(), movie.ID()); !errors.Is(err, domain.ErrMovieNotFound) {
		t.Errorf("get error = %v, want not found", err)
	}
}

func TestMissingMovie(t *testing.T) {
	pool := openTestPool(t)
	movies := repository.NewMovies(pool, pool)
	id := uuid.New()

	if _, err := movies.Get(t.Context(), id); !errors.Is(err, domain.ErrMovieNotFound) {
		t.Errorf("get error = %v", err)
	}
	if err := movies.Delete(t.Context(), id); !errors.Is(err, domain.ErrMovieNotFound) {
		t.Errorf("delete error = %v", err)
	}
	err := movies.Update(t.Context(), id, func(*domain.Movie) error { t.Error("change was called"); return nil })
	if !errors.Is(err, domain.ErrMovieNotFound) {
		t.Errorf("update error = %v", err)
	}
}

func TestUpdateReplacesDetailsAndGenres(t *testing.T) {
	pool := openTestPool(t)
	movies := repository.NewMovies(pool, pool)
	movie := newMovie(t, pool, uniqueTitle(), "2021-10-22", "drama", "war")
	create(t, pool, movie)
	replacement := newMovie(t, pool, uniqueTitle(), "2024-03-01", "sci-fi").Details()
	replacement.PosterURL = nil

	err := movies.Update(t.Context(), movie.ID(), func(m *domain.Movie) error {
		return m.Revise(replacement, domain.StatusNowShowing, time.Now())
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := movies.Get(t.Context(), movie.ID())
	if err != nil {
		t.Fatal(err)
	}
	details := got.Details()
	if details.Title != replacement.Title || details.PosterURL != nil || got.Status() != domain.StatusNowShowing {
		t.Errorf("movie = %+v, status %s", details, got.Status())
	}
	if len(details.Genres) != 1 || details.Genres[0].Slug != "sci-fi" {
		t.Errorf("genres = %v", details.Genres)
	}
	if !got.CreatedAt().Equal(movie.CreatedAt()) {
		t.Error("created_at changed")
	}
}

func TestConcurrentUpdatesCannotBypassStatusRules(t *testing.T) {
	pool := openTestPool(t)
	movies := repository.NewMovies(pool, pool)
	movie := newMovie(t, pool, uniqueTitle(), "2021-10-22", "drama")
	create(t, pool, movie)

	const attempts = 8
	results := make(chan error, attempts)
	var group sync.WaitGroup
	for i := range attempts {
		target := []domain.Status{domain.StatusNowShowing, domain.StatusComingSoon}[i%2]
		group.Go(func() {
			results <- movies.Update(t.Context(), movie.ID(), func(m *domain.Movie) error {
				if m.Status() != domain.StatusDraft {
					return domain.ErrInvalidStatusTransition
				}
				time.Sleep(20 * time.Millisecond)
				return m.Revise(m.Details(), target, time.Now())
			})
		})
	}
	group.Wait()
	close(results)

	succeeded := 0
	for err := range results {
		if err == nil {
			succeeded++
		} else if !errors.Is(err, domain.ErrInvalidStatusTransition) {
			t.Errorf("unexpected error: %v", err)
		}
	}
	if succeeded != 1 {
		t.Errorf("%d updates saw the draft, want 1", succeeded)
	}
}

func TestListFiltersAndPaginates(t *testing.T) {
	pool := openTestPool(t)
	movies := repository.NewMovies(pool, pool)
	marker := uuid.New().String()
	oldest := newMovie(t, pool, "A "+marker+" 100%", "2001-01-01", "drama")
	middle := newMovie(t, pool, "B "+marker, "2002-01-01", "drama", "war")
	newest := newMovie(t, pool, "C "+marker, "2003-01-01", "war")
	for _, movie := range []*domain.Movie{oldest, middle, newest} {
		create(t, pool, movie)
	}
	err := movies.Update(t.Context(), newest.ID(), func(m *domain.Movie) error {
		return m.Revise(m.Details(), domain.StatusNowShowing, time.Now())
	})
	if err != nil {
		t.Fatal(err)
	}

	draft, drama, wildcard := domain.StatusDraft, domain.GenreSlug("drama"), marker+"%"
	percent := marker + " 100%"
	tests := map[string]struct {
		filter usecases.MovieFilter
		want   []*domain.Movie
		total  int64
	}{
		"newest first":       {usecases.MovieFilter{Search: &marker, Limit: 10}, []*domain.Movie{newest, middle, oldest}, 3},
		"second page":        {usecases.MovieFilter{Search: &marker, Limit: 2, Offset: 2}, []*domain.Movie{oldest}, 3},
		"past the end":       {usecases.MovieFilter{Search: &marker, Limit: 2, Offset: 4}, nil, 3},
		"by status":          {usecases.MovieFilter{Search: &marker, Status: &draft, Limit: 10}, []*domain.Movie{middle, oldest}, 2},
		"by genre":           {usecases.MovieFilter{Search: &marker, GenreSlug: &drama, Limit: 10}, []*domain.Movie{middle, oldest}, 2},
		"literal percent":    {usecases.MovieFilter{Search: &percent, Limit: 10}, []*domain.Movie{oldest}, 1},
		"no wildcard search": {usecases.MovieFilter{Search: &wildcard, Limit: 10}, nil, 0},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			page, err := movies.List(t.Context(), test.filter)
			if err != nil {
				t.Fatal(err)
			}
			if page.Total != test.total || len(page.Movies) != len(test.want) {
				t.Fatalf("total = %d, count = %d, want %d and %d", page.Total, len(page.Movies), test.total, len(test.want))
			}
			for i, movie := range page.Movies {
				if movie.ID() != test.want[i].ID() {
					t.Errorf("position %d = %s, want %s", i, movie.Details().Title, test.want[i].Details().Title)
				}
			}
		})
	}
}

func TestDeleteRemovesMovieAndItsGenreLinks(t *testing.T) {
	pool := openTestPool(t)
	movies := repository.NewMovies(pool, pool)
	movie := newMovie(t, pool, uniqueTitle(), "2021-10-22", "drama")
	create(t, pool, movie)

	if err := movies.Delete(t.Context(), movie.ID()); err != nil {
		t.Fatal(err)
	}
	var links int
	err := pool.QueryRow(t.Context(), "SELECT count(*) FROM movie_genres WHERE movie_id = $1", movie.ID().String()).Scan(&links)
	if err != nil || links != 0 {
		t.Errorf("links = %d, %v", links, err)
	}
}

func openReadOnlyTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	poolConfig := openTestPool(t).Config()
	poolConfig.ConnConfig.RuntimeParams["default_transaction_read_only"] = "on"
	pool, err := pgxpool.NewWithConfig(t.Context(), poolConfig)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestCommandsNeverUseReadDatabase(t *testing.T) {
	write := openTestPool(t)
	closed := openTestPool(t)
	closed.Close()
	movies := repository.NewMovies(closed, write)
	movie := newMovie(t, write, uniqueTitle(), "2021-10-22", "drama")

	if _, err := repository.NewGenres(closed, write).FindBySlugs(t.Context(), []domain.GenreSlug{"drama"}); err != nil {
		t.Errorf("find genres: %v", err)
	}
	if err := movies.Create(t.Context(), movie); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := movies.Update(t.Context(), movie.ID(), func(*domain.Movie) error { return nil }); err != nil {
		t.Errorf("update: %v", err)
	}
	if err := movies.Delete(t.Context(), movie.ID()); err != nil {
		t.Errorf("delete: %v", err)
	}
}

func TestQueriesNeverUseWriteDatabase(t *testing.T) {
	pool := openTestPool(t)
	movie := newMovie(t, pool, uniqueTitle(), "2021-10-22", "drama")
	create(t, pool, movie)
	closed := openTestPool(t)
	closed.Close()
	readOnly := openReadOnlyTestPool(t)
	movies := repository.NewMovies(readOnly, closed)

	if _, err := movies.Get(t.Context(), movie.ID()); err != nil {
		t.Errorf("get: %v", err)
	}
	if _, err := movies.List(t.Context(), usecases.MovieFilter{Limit: 1}); err != nil {
		t.Errorf("list: %v", err)
	}
	if _, err := repository.NewGenres(readOnly, closed).List(t.Context()); err != nil {
		t.Errorf("list genres: %v", err)
	}
}
