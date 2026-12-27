package repository

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/domain"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/repository/entity"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/usecases"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/sql"
)

const (
	uniqueViolation           = "23505"
	uniqueTitleAndReleaseDate = "movies_title_release_date_key"
)

var (
	readWrite        = pgx.TxOptions{}
	readOnlySnapshot = pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
)

type Movies struct {
	read  *pgxpool.Pool
	write *pgxpool.Pool
}

var _ usecases.MovieRepository = (*Movies)(nil)

func NewMovies(read, write *pgxpool.Pool) *Movies {
	return &Movies{read: read, write: write}
}

func (m *Movies) Create(ctx context.Context, movie *domain.Movie) error {
	err := inTransaction(ctx, m.write, readWrite, func(queries *sql.Queries) error {
		if err := queries.CreateMovie(ctx, entity.CreateMovieParams(movie)); err != nil {
			return apperror.Trace(err)
		}
		return addGenres(ctx, queries, movie)
	})
	return apperror.Trace(describe("create movie", err))
}

func (m *Movies) Get(ctx context.Context, id uuid.UUID) (*domain.Movie, error) {
	var movie *domain.Movie
	err := inTransaction(ctx, m.read, readOnlySnapshot, func(queries *sql.Queries) error {
		row, err := queries.GetMovie(ctx, entity.UUID(id))
		if err != nil {
			return apperror.Trace(err)
		}
		movie, err = withGenres(ctx, queries, row)
		return apperror.Trace(err)
	})
	if err != nil {
		return nil, apperror.Trace(describe("get movie", err))
	}
	return movie, nil
}

func (m *Movies) List(ctx context.Context, filter usecases.MovieFilter) (usecases.MoviePage, error) {
	var page usecases.MoviePage
	err := inTransaction(ctx, m.read, readOnlySnapshot, func(queries *sql.Queries) error {
		total, err := queries.CountMovies(ctx, entity.CountMoviesParams(filter))
		if err != nil {
			return apperror.Trace(err)
		}
		rows, err := queries.ListMovies(ctx, entity.ListMoviesParams(filter))
		if err != nil {
			return apperror.Trace(err)
		}
		movies, err := allWithGenres(ctx, queries, rows)
		page = usecases.MoviePage{Movies: movies, Total: total}
		return apperror.Trace(err)
	})
	if err != nil {
		return usecases.MoviePage{}, apperror.Trace(describe("list movies", err))
	}
	return page, nil
}

func (m *Movies) Update(ctx context.Context, id uuid.UUID, change func(*domain.Movie) error) error {
	err := inTransaction(ctx, m.write, readWrite, func(queries *sql.Queries) error {
		row, err := queries.GetMovieForUpdate(ctx, entity.UUID(id))
		if err != nil {
			return apperror.Trace(err)
		}
		movie, err := withGenres(ctx, queries, row)
		if err != nil {
			return apperror.Trace(err)
		}
		if err := change(movie); err != nil {
			return apperror.Trace(err)
		}
		return save(ctx, queries, movie)
	})
	return apperror.Trace(describe("update movie", err))
}

func (m *Movies) Delete(ctx context.Context, id uuid.UUID) error {
	deleted, err := sql.New(m.write).DeleteMovie(ctx, entity.UUID(id))
	if err != nil {
		return apperror.Trace(describe("delete movie", err))
	}
	if deleted == 0 {
		return apperror.Trace(domain.ErrMovieNotFound)
	}
	return nil
}

func inTransaction(ctx context.Context, pool *pgxpool.Pool, options pgx.TxOptions, work func(*sql.Queries) error) error {
	return pgx.BeginTxFunc(ctx, pool, options, func(tx pgx.Tx) error {
		return work(sql.New(tx))
	})
}

func save(ctx context.Context, queries *sql.Queries, movie *domain.Movie) error {
	if err := queries.UpdateMovie(ctx, entity.UpdateMovieParams(movie)); err != nil {
		return apperror.Trace(err)
	}
	if err := queries.RemoveGenresFromMovie(ctx, entity.UUID(movie.ID())); err != nil {
		return apperror.Trace(err)
	}
	return addGenres(ctx, queries, movie)
}

func addGenres(ctx context.Context, queries *sql.Queries, movie *domain.Movie) error {
	return apperror.Trace(queries.AddGenresToMovie(ctx, entity.AddGenresParams(movie)))
}

func withGenres(ctx context.Context, queries *sql.Queries, row sql.Movie) (*domain.Movie, error) {
	movies, err := allWithGenres(ctx, queries, []sql.Movie{row})
	if err != nil {
		return nil, err
	}
	return movies[0], nil
}

func allWithGenres(ctx context.Context, queries *sql.Queries, rows []sql.Movie) ([]*domain.Movie, error) {
	genreRows, err := queries.ListGenresOfMovies(ctx, entity.MovieIDs(rows))
	if err != nil {
		return nil, apperror.Trace(err)
	}
	return entity.MoviesFromRows(rows, genreRows)
}

func describe(operation string, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%w: %w", domain.ErrMovieNotFound, err)
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation && pgErr.ConstraintName == uniqueTitleAndReleaseDate {
		return domain.ErrMovieAlreadyExists.WithCause(err)
	}
	return fmt.Errorf("%s: %w", operation, err)
}
