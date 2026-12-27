package entity

import (
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/domain"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/usecases"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/sql"
)

func MoviesFromRows(rows []sql.Movie, genreRows []sql.ListGenresOfMoviesRow) ([]*domain.Movie, error) {
	genres := genresByMovie(genreRows)
	movies := make([]*domain.Movie, 0, len(rows))
	for _, row := range rows {
		movie, err := movieFromRow(row, genres[row.ID])
		if err != nil {
			return nil, err
		}
		movies = append(movies, movie)
	}
	return movies, nil
}

func MovieIDs(rows []sql.Movie) []pgtype.UUID {
	ids := make([]pgtype.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	return ids
}

func CreateMovieParams(movie *domain.Movie) sql.CreateMovieParams {
	details := movie.Details()
	return sql.CreateMovieParams{
		ID:              UUID(movie.ID()),
		Title:           string(details.Title),
		Synopsis:        string(details.Synopsis),
		DurationMinutes: int32(details.Duration.Minutes()),
		ReleaseDate:     dateOf(details.ReleaseDate),
		AgeRating:       string(details.AgeRating),
		PosterUrl:       convertPointer[string](details.PosterURL),
		Status:          string(movie.Status()),
		CreatedAt:       timestampOf(movie.CreatedAt()),
		UpdatedAt:       timestampOf(movie.UpdatedAt()),
	}
}

func UpdateMovieParams(movie *domain.Movie) sql.UpdateMovieParams {
	details := movie.Details()
	return sql.UpdateMovieParams{
		ID:              UUID(movie.ID()),
		Title:           string(details.Title),
		Synopsis:        string(details.Synopsis),
		DurationMinutes: int32(details.Duration.Minutes()),
		ReleaseDate:     dateOf(details.ReleaseDate),
		AgeRating:       string(details.AgeRating),
		PosterUrl:       convertPointer[string](details.PosterURL),
		Status:          string(movie.Status()),
		UpdatedAt:       timestampOf(movie.UpdatedAt()),
	}
}

func AddGenresParams(movie *domain.Movie) sql.AddGenresToMovieParams {
	genres := movie.Details().Genres
	ids := make([]pgtype.UUID, 0, len(genres))
	for _, genre := range genres {
		ids = append(ids, UUID(genre.ID))
	}
	return sql.AddGenresToMovieParams{MovieID: UUID(movie.ID()), GenreIds: ids}
}

func CountMoviesParams(filter usecases.MovieFilter) sql.CountMoviesParams {
	return sql.CountMoviesParams{
		Status:    convertPointer[string](filter.Status),
		Search:    filter.Search,
		GenreSlug: convertPointer[string](filter.GenreSlug),
	}
}

func ListMoviesParams(filter usecases.MovieFilter) sql.ListMoviesParams {
	return sql.ListMoviesParams{
		Status:    convertPointer[string](filter.Status),
		Search:    filter.Search,
		GenreSlug: convertPointer[string](filter.GenreSlug),
		RowLimit:  filter.Limit,
		RowOffset: filter.Offset,
	}
}

func movieFromRow(row sql.Movie, genres []domain.Genre) (*domain.Movie, error) {
	duration, err := domain.DurationFromMinutes(int(row.DurationMinutes))
	if err != nil {
		return nil, apperror.Trace(fmt.Errorf("stored movie %s has %d duration minutes", row.ID, row.DurationMinutes))
	}
	details := domain.Details{
		Title:       domain.Title(row.Title),
		Synopsis:    domain.Synopsis(row.Synopsis),
		Duration:    duration,
		ReleaseDate: domain.ReleaseDateOf(row.ReleaseDate.Time),
		AgeRating:   domain.AgeRating(row.AgeRating),
		PosterURL:   convertPointer[domain.PosterURL](row.PosterUrl),
		Genres:      genres,
	}
	return domain.RestoreMovie(
		row.ID.Bytes, details, domain.Status(row.Status),
		row.CreatedAt.Time.UTC(), row.UpdatedAt.Time.UTC(),
	), nil
}
