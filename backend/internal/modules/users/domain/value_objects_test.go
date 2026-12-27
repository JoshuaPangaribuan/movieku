package domain_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/domain"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/testcase"
)

type ValueObjectSuite struct {
	suite.Suite
}

func TestValueObjectSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(ValueObjectSuite))
}

type parseCase[Value any] struct {
	raw     string
	want    Value
	wantErr error
}

func runParseCases[Value any](t *testing.T, parse func(string) (Value, error), cases map[string]parseCase[Value]) {
	t.Helper()
	testcase.RunParallel(t, cases, func(t *testing.T, test parseCase[Value]) {
		got, err := parse(test.raw)
		require.ErrorIs(t, err, test.wantErr)
		assert.Equal(t, test.want, got)
	})
}

func (s *ValueObjectSuite) TestParseEmail() {
	runParseCases(s.T(), domain.ParseEmail, map[string]parseCase[domain.Email]{
		"normalises case and spaces": {raw: " Ann@Example.com ", want: "ann@example.com"},
		"rejects a display name":     {raw: "Ann <ann@example.com>", wantErr: domain.ErrInvalidEmail},
		"rejects a missing domain":   {raw: "ann", wantErr: domain.ErrInvalidEmail},
		"rejects an oversized email": {raw: strings.Repeat("a", 250) + "@example.com", wantErr: domain.ErrInvalidEmail},
	})
}

func (s *ValueObjectSuite) TestParseFirstName() {
	runParseCases(s.T(), domain.ParseFirstName, map[string]parseCase[domain.FirstName]{
		"trims spaces":                {raw: " Ann ", want: "Ann"},
		"rejects blank text":          {raw: "  ", wantErr: domain.ErrInvalidFirstName},
		"rejects 101 characters":      {raw: strings.Repeat("a", 101), wantErr: domain.ErrInvalidFirstName},
		"rejects a control character": {raw: "An\nn", wantErr: domain.ErrInvalidFirstName},
	})
}

func (s *ValueObjectSuite) TestParseLastName() {
	runParseCases(s.T(), domain.ParseLastName, map[string]parseCase[domain.LastName]{
		"trims spaces":       {raw: " Lee ", want: "Lee"},
		"rejects blank text": {raw: "", wantErr: domain.ErrInvalidLastName},
	})
}

func (s *ValueObjectSuite) TestParsePhoneNumber() {
	runParseCases(s.T(), domain.ParsePhoneNumber, map[string]parseCase[domain.PhoneNumber]{
		"accepts international format": {raw: "+6281234567890", want: "+6281234567890"},
		"rejects a local number":       {raw: "081234567890", wantErr: domain.ErrInvalidPhoneNumber},
		"rejects country code zero":    {raw: "+0812345678", wantErr: domain.ErrInvalidPhoneNumber},
		"rejects too many digits":      {raw: "+6281234567890123", wantErr: domain.ErrInvalidPhoneNumber},
	})
}

func (s *ValueObjectSuite) TestParseBirthDate() {
	type testCase struct {
		raw     string
		wantErr error
	}
	now := time.Date(2026, time.December, 26, 9, 0, 0, 0, time.UTC)

	testcase.RunParallel(s.T(), map[string]testCase{
		"accepts a past date":        {raw: "1990-01-31"},
		"accepts today":              {raw: "2026-12-26"},
		"rejects tomorrow":           {raw: "2026-12-27", wantErr: domain.ErrInvalidBirthDate},
		"rejects before 1900":        {raw: "1899-12-31", wantErr: domain.ErrInvalidBirthDate},
		"rejects an impossible date": {raw: "1990-02-30", wantErr: domain.ErrInvalidBirthDate},
	}, func(t *testing.T, test testCase) {
		got, err := domain.ParseBirthDate(test.raw, now)

		require.ErrorIs(t, err, test.wantErr)
		if test.wantErr == nil {
			assert.Equal(t, test.raw, got.String())
		}
	})
}
