package domain

import (
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxTitleLength     = 200
	maxSynopsisLength  = 5000
	maxPosterURLLength = 2048
	maxDuration        = 24 * time.Hour
)

type Title string

func ParseTitle(raw string) (Title, error) {
	title := strings.TrimSpace(raw)
	if title == "" || !IsStorableText(title, maxTitleLength) {
		return "", ErrInvalidTitle
	}
	return Title(title), nil
}

type Synopsis string

func ParseSynopsis(raw string) (Synopsis, error) {
	synopsis := strings.TrimSpace(raw)
	if !IsStorableText(synopsis, maxSynopsisLength) {
		return "", ErrInvalidSynopsis
	}
	return Synopsis(synopsis), nil
}

type Duration time.Duration

func DurationFromMinutes(minutes int) (Duration, error) {
	if minutes < 1 || minutes > int(maxDuration/time.Minute) {
		return 0, ErrInvalidDuration
	}
	return Duration(time.Duration(minutes) * time.Minute), nil
}

func (d Duration) Minutes() int { return int(time.Duration(d) / time.Minute) }

type ReleaseDate struct {
	midnightUTC time.Time
}

func ParseReleaseDate(raw string) (ReleaseDate, error) {
	date, err := time.Parse(time.DateOnly, raw)
	if err != nil || date.Year() < 1 {
		return ReleaseDate{}, ErrInvalidReleaseDate
	}
	return ReleaseDate{midnightUTC: date}, nil
}

func ReleaseDateOf(moment time.Time) ReleaseDate {
	year, month, day := moment.Date()
	return ReleaseDate{midnightUTC: time.Date(year, month, day, 0, 0, 0, 0, time.UTC)}
}

func (d ReleaseDate) Time() time.Time { return d.midnightUTC }

func (d ReleaseDate) String() string { return d.midnightUTC.Format(time.DateOnly) }

type AgeRating string

var ageRatings = []AgeRating{"G", "PG", "PG-13", "R", "NC-17"}

func ParseAgeRating(raw string) (AgeRating, error) {
	rating := AgeRating(raw)
	if !slices.Contains(ageRatings, rating) {
		return "", ErrInvalidAgeRating
	}
	return rating, nil
}

type PosterURL string

func ParsePosterURL(raw string) (PosterURL, error) {
	parsed, err := url.Parse(raw)
	if err != nil || !IsStorableText(raw, maxPosterURLLength) {
		return "", ErrInvalidPosterURL
	}
	isWeb := parsed.Scheme == "http" || parsed.Scheme == "https"
	if !isWeb || parsed.Hostname() == "" {
		return "", ErrInvalidPosterURL
	}
	return PosterURL(raw), nil
}

func IsStorableText(text string, maxCharacters int) bool {
	return utf8.ValidString(text) &&
		!strings.ContainsRune(text, 0) &&
		utf8.RuneCountInString(text) <= maxCharacters
}
