package domain

import (
	"regexp"
	"uuid"
)

const maxGenreSlugLength = 50

var genreSlugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

type GenreSlug string

type Genre struct {
	ID   uuid.UUID
	Slug GenreSlug
	Name string
}

func ParseGenreSlug(raw string) (GenreSlug, error) {
	if len(raw) > maxGenreSlugLength || !genreSlugPattern.MatchString(raw) {
		return "", ErrInvalidGenres
	}
	return GenreSlug(raw), nil
}

func ParseGenreSlugs(raw []string) ([]GenreSlug, error) {
	if len(raw) == 0 {
		return nil, ErrInvalidGenres
	}

	seen := make(map[GenreSlug]bool, len(raw))
	slugs := make([]GenreSlug, 0, len(raw))
	for _, text := range raw {
		slug, err := ParseGenreSlug(text)
		if err != nil {
			return nil, err
		}
		if seen[slug] {
			return nil, ErrInvalidGenres
		}
		seen[slug] = true
		slugs = append(slugs, slug)
	}
	return slugs, nil
}
