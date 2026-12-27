package query

import (
	"context"
	"strings"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/domain"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/usecases"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
)

const (
	maxPage         = 1_000_000
	maxPageSize     = 100
	maxSearchLength = 200
)

var (
	errInvalidPagination = apperror.Invalid("MOVIE_INVALID_PAGINATION", "page must be between 1 and 1000000 and page_size between 1 and 100")
	errInvalidSearch     = apperror.Invalid("MOVIE_INVALID_SEARCH", "q must be at most 200 characters")
)

func (q *MovieQuery) List(ctx context.Context, input usecases.ListMoviesInput) (usecases.MoviePage, error) {
	filter, err := filterFrom(input)
	if err != nil {
		return usecases.MoviePage{}, err
	}
	return q.movies.List(ctx, filter)
}

func filterFrom(input usecases.ListMoviesInput) (usecases.MovieFilter, error) {
	if input.Page < 1 || input.Page > maxPage || input.PageSize < 1 || input.PageSize > maxPageSize {
		return usecases.MovieFilter{}, apperror.Trace(errInvalidPagination)
	}
	filter := usecases.MovieFilter{
		Limit:  int64(input.PageSize),
		Offset: int64(input.Page-1) * int64(input.PageSize),
	}

	if input.Status != "" {
		status, err := domain.ParseStatus(input.Status)
		if err != nil {
			return usecases.MovieFilter{}, apperror.Trace(err)
		}
		filter.Status = &status
	}
	if input.GenreSlug != "" {
		slug, err := domain.ParseGenreSlug(input.GenreSlug)
		if err != nil {
			return usecases.MovieFilter{}, apperror.Trace(err)
		}
		filter.GenreSlug = &slug
	}
	if search := strings.TrimSpace(input.Search); search != "" {
		if !domain.IsStorableText(search, maxSearchLength) {
			return usecases.MovieFilter{}, apperror.Trace(errInvalidSearch)
		}
		filter.Search = &search
	}
	return filter, nil
}
