package domain

import "github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"

var (
	ErrMovieNotFound           = apperror.NotFound("MOVIE_NOT_FOUND", "movie not found")
	ErrMovieAlreadyExists      = apperror.Conflict("MOVIE_ALREADY_EXISTS", "a movie with this title and release date already exists")
	ErrInvalidStatusTransition = apperror.Conflict("MOVIE_INVALID_STATUS_TRANSITION", "movie cannot move to the requested status")

	ErrInvalidMovieID     = apperror.Invalid("MOVIE_INVALID_ID", "movie id must be a UUID")
	ErrInvalidTitle       = apperror.Invalid("MOVIE_INVALID_TITLE", "title must be between 1 and 200 characters")
	ErrInvalidSynopsis    = apperror.Invalid("MOVIE_INVALID_SYNOPSIS", "synopsis must be at most 5000 characters")
	ErrInvalidDuration    = apperror.Invalid("MOVIE_INVALID_DURATION", "duration_minutes must be between 1 and 1440")
	ErrInvalidReleaseDate = apperror.Invalid("MOVIE_INVALID_RELEASE_DATE", "release_date must be a date formatted as YYYY-MM-DD")
	ErrInvalidAgeRating   = apperror.Invalid("MOVIE_INVALID_AGE_RATING", "age_rating must be one of G, PG, PG-13, R, NC-17")
	ErrInvalidPosterURL   = apperror.Invalid("MOVIE_INVALID_POSTER_URL", "poster_url must be an http or https URL of at most 2048 characters")
	ErrInvalidStatus      = apperror.Invalid("MOVIE_INVALID_STATUS", "status must be one of draft, coming_soon, now_showing, ended")
	ErrInvalidGenres      = apperror.Invalid("MOVIE_INVALID_GENRES", "genres must contain at least one valid genre slug and no duplicates")
	ErrGenreNotFound      = apperror.Invalid("GENRE_NOT_FOUND", "one or more genres do not exist")
)
