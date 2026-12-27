package domain_test

import (
	"strings"
	"testing"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/domain"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/testcase"
)

type ValueObjectSuite struct {
	suite.Suite
}

func TestValueObjectSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(ValueObjectSuite))
}

type parseCase struct {
	raw     string
	wantErr error
}

func runParseCases[Value any](t *testing.T, parse func(string) (Value, error), cases map[string]parseCase) {
	t.Helper()
	testcase.RunParallel(t, cases, func(t *testing.T, test parseCase) {
		_, err := parse(test.raw)
		require.ErrorIs(t, err, test.wantErr)
	})
}

func (s *ValueObjectSuite) TestParseTitle() {
	runParseCases(s.T(), domain.ParseTitle, map[string]parseCase{
		"accepts a title":                    {raw: "Dune"},
		"counts characters instead of bytes": {raw: strings.Repeat("é", 200)},
		"rejects blank text":                 {raw: "  ", wantErr: domain.ErrInvalidTitle},
		"rejects 201 characters":             {raw: strings.Repeat("a", 201), wantErr: domain.ErrInvalidTitle},
		"rejects a NUL character":            {raw: "Du\x00ne", wantErr: domain.ErrInvalidTitle},
	})
}

func (s *ValueObjectSuite) TestParseSynopsis() {
	runParseCases(s.T(), domain.ParseSynopsis, map[string]parseCase{
		"accepts empty text":      {raw: ""},
		"rejects 5001 characters": {raw: strings.Repeat("a", 5001), wantErr: domain.ErrInvalidSynopsis},
		"rejects a NUL character": {raw: "\x00a", wantErr: domain.ErrInvalidSynopsis},
	})
}

func (s *ValueObjectSuite) TestParseAgeRating() {
	runParseCases(s.T(), domain.ParseAgeRating, map[string]parseCase{
		"accepts a known rating":     {raw: "PG-13"},
		"rejects a lowercase rating": {raw: "pg-13", wantErr: domain.ErrInvalidAgeRating},
	})
}

func (s *ValueObjectSuite) TestParsePosterURL() {
	runParseCases(s.T(), domain.ParsePosterURL, map[string]parseCase{
		"accepts https":           {raw: "https://example.com/a.jpg"},
		"rejects a script":        {raw: "javascript:alert(1)", wantErr: domain.ErrInvalidPosterURL},
		"rejects a relative path": {raw: "/a.jpg", wantErr: domain.ErrInvalidPosterURL},
		"rejects a missing host":  {raw: "https:///a.jpg", wantErr: domain.ErrInvalidPosterURL},
	})
}

func (s *ValueObjectSuite) TestParseReleaseDate() {
	runParseCases(s.T(), domain.ParseReleaseDate, map[string]parseCase{
		"accepts a date":             {raw: "2021-10-22"},
		"rejects an impossible date": {raw: "2021-02-30", wantErr: domain.ErrInvalidReleaseDate},
		"rejects year zero":          {raw: "0000-01-01", wantErr: domain.ErrInvalidReleaseDate},
		"rejects a timestamp":        {raw: "2021-10-22T00:00:00Z", wantErr: domain.ErrInvalidReleaseDate},
	})
}

func (s *ValueObjectSuite) TestParseMovieID() {
	runParseCases(s.T(), domain.ParseMovieID, map[string]parseCase{
		"accepts a UUID":   {raw: uuid.New().String()},
		"rejects a number": {raw: "42", wantErr: domain.ErrInvalidMovieID},
	})
}

func (s *ValueObjectSuite) TestDurationFromMinutes() {
	type testCase struct {
		minutes int
		wantErr error
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"rejects negative":     {minutes: -1, wantErr: domain.ErrInvalidDuration},
		"rejects zero":         {minutes: 0, wantErr: domain.ErrInvalidDuration},
		"accepts one minute":   {minutes: 1},
		"accepts a full day":   {minutes: 1440},
		"rejects over one day": {minutes: 1441, wantErr: domain.ErrInvalidDuration},
	}, func(t *testing.T, test testCase) {
		duration, err := domain.DurationFromMinutes(test.minutes)

		require.ErrorIs(t, err, test.wantErr)
		if test.wantErr == nil {
			assert.Equal(t, test.minutes, duration.Minutes())
		}
	})
}

func (s *ValueObjectSuite) TestParseGenreSlugs() {
	type testCase struct {
		raw     []string
		want    []domain.GenreSlug
		wantErr error
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"accepts distinct slugs": {raw: []string{"sci-fi", "drama"}, want: []domain.GenreSlug{"sci-fi", "drama"}},
		"rejects no slugs":       {raw: nil, wantErr: domain.ErrInvalidGenres},
		"rejects duplicates":     {raw: []string{"drama", "drama"}, wantErr: domain.ErrInvalidGenres},
		"rejects uppercase":      {raw: []string{"Drama"}, wantErr: domain.ErrInvalidGenres},
		"rejects blank":          {raw: []string{""}, wantErr: domain.ErrInvalidGenres},
	}, func(t *testing.T, test testCase) {
		got, err := domain.ParseGenreSlugs(test.raw)

		require.ErrorIs(t, err, test.wantErr)
		assert.Equal(t, test.want, got)
	})
}
