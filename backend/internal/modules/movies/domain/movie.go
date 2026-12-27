package domain

import (
	"slices"
	"time"
	"uuid"
)

type Details struct {
	Title       Title
	Synopsis    Synopsis
	Duration    Duration
	ReleaseDate ReleaseDate
	AgeRating   AgeRating
	PosterURL   *PosterURL
	Genres      []Genre
}

type Movie struct {
	id        uuid.UUID
	details   Details
	status    Status
	createdAt time.Time
	updatedAt time.Time
}

func ParseMovieID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.UUID{}, ErrInvalidMovieID
	}
	return id, nil
}

func NewMovie(details Details, now time.Time) (*Movie, error) {
	if len(details.Genres) == 0 {
		return nil, ErrInvalidGenres
	}
	moment := storedPrecision(now)
	return RestoreMovie(uuid.NewV7(), details, StatusDraft, moment, moment), nil
}

func RestoreMovie(id uuid.UUID, details Details, status Status, createdAt, updatedAt time.Time) *Movie {
	return &Movie{id: id, details: details, status: status, createdAt: createdAt, updatedAt: updatedAt}
}

func (m *Movie) Revise(details Details, status Status, now time.Time) error {
	if len(details.Genres) == 0 {
		return ErrInvalidGenres
	}
	if !m.status.CanMoveTo(status) {
		return ErrInvalidStatusTransition
	}
	m.details = details
	m.status = status
	m.updatedAt = storedPrecision(now)
	return nil
}

func (m *Movie) ID() uuid.UUID { return m.id }

func (m *Movie) Details() Details {
	details := m.details
	details.Genres = slices.Clone(details.Genres)
	return details
}

func (m *Movie) Status() Status { return m.status }

func (m *Movie) CreatedAt() time.Time { return m.createdAt }

func (m *Movie) UpdatedAt() time.Time { return m.updatedAt }

func storedPrecision(moment time.Time) time.Time {
	return moment.UTC().Truncate(time.Microsecond)
}
