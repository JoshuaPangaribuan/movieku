package usecases

import (
	"context"
	"uuid"
)

type MovieCommand interface {
	Create(ctx context.Context, input MovieInput) (uuid.UUID, error)
	Update(ctx context.Context, id uuid.UUID, input UpdateMovieInput) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type MovieInput struct {
	Title           string
	Synopsis        string
	DurationMinutes int
	ReleaseDate     string
	AgeRating       string
	PosterURL       *string
	GenreSlugs      []string
}

type UpdateMovieInput struct {
	MovieInput
	Status string
}
