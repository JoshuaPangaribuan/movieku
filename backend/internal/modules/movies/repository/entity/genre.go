package entity

import (
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/domain"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/sql"
)

func GenresFromRows(rows []sql.Genre) []domain.Genre {
	genres := make([]domain.Genre, 0, len(rows))
	for _, row := range rows {
		genres = append(genres, genreFromRow(row))
	}
	return genres
}

func GenreSlugs(slugs []domain.GenreSlug) []string {
	texts := make([]string, 0, len(slugs))
	for _, slug := range slugs {
		texts = append(texts, string(slug))
	}
	return texts
}

func genresByMovie(rows []sql.ListGenresOfMoviesRow) map[pgtype.UUID][]domain.Genre {
	genres := make(map[pgtype.UUID][]domain.Genre)
	for _, row := range rows {
		genre := genreFromRow(sql.Genre{ID: row.ID, Slug: row.Slug, Name: row.Name})
		genres[row.MovieID] = append(genres[row.MovieID], genre)
	}
	return genres
}

func genreFromRow(row sql.Genre) domain.Genre {
	return domain.Genre{ID: row.ID.Bytes, Slug: domain.GenreSlug(row.Slug), Name: row.Name}
}
