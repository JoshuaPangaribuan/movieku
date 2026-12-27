package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/domain"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/repository/entity"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/usecases"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/sql"
)

type Genres struct {
	read  *sql.Queries
	write *sql.Queries
}

var _ usecases.GenreRepository = (*Genres)(nil)

func NewGenres(read, write *pgxpool.Pool) *Genres {
	return &Genres{read: sql.New(read), write: sql.New(write)}
}

func (g *Genres) List(ctx context.Context) ([]domain.Genre, error) {
	rows, err := g.read.ListGenres(ctx)
	if err != nil {
		return nil, apperror.Trace(fmt.Errorf("list genres: %w", err))
	}
	return entity.GenresFromRows(rows), nil
}

func (g *Genres) FindBySlugs(ctx context.Context, slugs []domain.GenreSlug) ([]domain.Genre, error) {
	rows, err := g.write.ListGenresBySlugs(ctx, entity.GenreSlugs(slugs))
	if err != nil {
		return nil, apperror.Trace(fmt.Errorf("find genres by slugs: %w", err))
	}
	return entity.GenresFromRows(rows), nil
}
