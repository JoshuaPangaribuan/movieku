package command

import (
	"context"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/domain"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/usecases"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
)

func (c *MovieCommand) detailsFrom(ctx context.Context, input usecases.MovieInput) (domain.Details, error) {
	details, err := parseDetailsWithoutGenres(input)
	if err != nil {
		return domain.Details{}, err
	}
	details.Genres, err = c.existingGenres(ctx, input.GenreSlugs)
	if err != nil {
		return domain.Details{}, err
	}
	return details, nil
}

func (c *MovieCommand) existingGenres(ctx context.Context, rawSlugs []string) ([]domain.Genre, error) {
	slugs, err := domain.ParseGenreSlugs(rawSlugs)
	if err != nil {
		return nil, apperror.Trace(err)
	}
	genres, err := c.genres.FindBySlugs(ctx, slugs)
	if err != nil {
		return nil, err
	}
	if len(genres) != len(slugs) {
		return nil, apperror.Trace(domain.ErrGenreNotFound)
	}
	return genres, nil
}

func parseDetailsWithoutGenres(input usecases.MovieInput) (domain.Details, error) {
	var details domain.Details
	var err error

	if details.Title, err = domain.ParseTitle(input.Title); err != nil {
		return details, apperror.Trace(err)
	}
	if details.Synopsis, err = domain.ParseSynopsis(input.Synopsis); err != nil {
		return details, apperror.Trace(err)
	}
	if details.Duration, err = domain.DurationFromMinutes(input.DurationMinutes); err != nil {
		return details, apperror.Trace(err)
	}
	if details.ReleaseDate, err = domain.ParseReleaseDate(input.ReleaseDate); err != nil {
		return details, apperror.Trace(err)
	}
	if details.AgeRating, err = domain.ParseAgeRating(input.AgeRating); err != nil {
		return details, apperror.Trace(err)
	}
	if input.PosterURL != nil {
		posterURL, err := domain.ParsePosterURL(*input.PosterURL)
		if err != nil {
			return details, apperror.Trace(err)
		}
		details.PosterURL = &posterURL
	}
	return details, nil
}
