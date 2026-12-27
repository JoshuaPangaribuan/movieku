package validator_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/testcase"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/validator"
)

type ValidatorSuite struct {
	suite.Suite
}

func TestValidatorSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(ValidatorSuite))
}

func (s *ValidatorSuite) TestValidateMessages() {
	type testCase struct {
		request     any
		wantMessage string
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"required": {
			request: struct {
				Value string `json:"value" validate:"required"`
			}{},
			wantMessage: "is required",
		},
		"minimum number": {
			request: struct {
				Value int `json:"value" validate:"min=1"`
			}{},
			wantMessage: "must be at least 1",
		},
		"maximum characters": {
			request: struct {
				Value string `json:"value" validate:"max=3"`
			}{Value: "éééé"},
			wantMessage: "must have at most 3 characters",
		},
		"minimum items": {
			request: struct {
				Value []string `json:"value" validate:"min=1"`
			}{Value: []string{}},
			wantMessage: "must have at least 1 items",
		},
		"unique items": {
			request: struct {
				Value []string `json:"value" validate:"unique"`
			}{Value: []string{"a", "a"}},
			wantMessage: "must not contain duplicates",
		},
		"web URL": {
			request: struct {
				Value *string `json:"value" validate:"omitnil,http_url"`
			}{Value: new("")},
			wantMessage: "must be an http or https URL",
		},
		"UUID": {
			request: struct {
				Value string `path:"value" validate:"uuid_rfc4122"`
			}{Value: "42"},
			wantMessage: "must be a UUID",
		},
		"date": {
			request: struct {
				Value string `json:"value" validate:"datetime=2006-01-02"`
			}{Value: "2021-02-30"},
			wantMessage: "must be a date formatted as YYYY-MM-DD",
		},
		"date and time": {
			request: struct {
				Value string `json:"value" validate:"datetime=2006-01-02 15:04"`
			}{Value: "x"},
			wantMessage: "must be a date and time formatted like 2006-01-02 15:04",
		},
		"email": {
			request: struct {
				Value string `json:"value" validate:"email"`
			}{Value: "x"},
			wantMessage: "must be an email address",
		},
		"phone number": {
			request: struct {
				Value string `json:"value" validate:"e164"`
			}{Value: "0812"},
			wantMessage: "must be a phone number in international format, such as +6281234567890",
		},
		"rule without its own message": {
			request: struct {
				Value string `query:"value" validate:"ip"`
			}{Value: "x"},
			wantMessage: "is invalid",
		},
	}, func(t *testing.T, test testCase) {
		err := validator.New().Validate(test.request)

		require.Error(t, err)
		got := apperror.From(err)
		assert.Equal(t, apperror.KindInvalid, got.Kind)
		assert.Equal(t, "VALIDATION_FAILED", got.Code)
		assert.Equal(t, []apperror.FieldError{{Field: "value", Message: test.wantMessage}}, got.Fields)
	})
}

func (s *ValidatorSuite) TestValidateFieldNames() {
	type inner struct {
		Name string `json:"name" validate:"required"`
	}
	type request struct {
		FromJSON  string  `json:"from_json,omitempty" validate:"required"`
		FromPath  string  `json:"-" path:"from_path" validate:"required"`
		FromQuery string  `query:"from_query" validate:"required"`
		Untagged  string  `validate:"required"`
		Nested    inner   `json:"nested"`
		List      []inner `json:"list" validate:"dive"`
	}

	testcase.RunParallel(s.T(), map[string]struct {
		request any
		want    []string
	}{
		"reports every field by its request name": {
			request: request{List: []inner{{Name: "ok"}, {}}},
			want:    []string{"from_json", "from_path", "from_query", "Untagged", "nested.name", "list[1].name"},
		},
	}, func(t *testing.T, test struct {
		request any
		want    []string
	}) {
		var got []string
		for _, field := range apperror.From(validator.New().Validate(test.request)).Fields {
			got = append(got, field.Field)
		}
		assert.Equal(t, test.want, got)
	})
}

func (s *ValidatorSuite) TestValidateAccepts() {
	type request struct {
		Title  string  `json:"title" validate:"required,max=200"`
		Poster *string `json:"poster" validate:"omitnil,http_url"`
		ID     string  `json:"-" path:"id" validate:"uuid_rfc4122"`
	}
	const id = "0198C0DE-0000-7000-8000-00000000000a"

	testcase.RunParallel(s.T(), map[string]any{
		"a struct":               request{Title: "Dune", ID: id},
		"a pointer":              &request{Title: "Dune", ID: id},
		"multibyte text":         request{Title: strings.Repeat("é", 200), ID: id},
		"an optional value":      request{Title: "Dune", Poster: new("https://example.com/a.jpg"), ID: id},
		"a struct without rules": struct{ Name string }{},
	}, func(t *testing.T, request any) {
		require.NoError(t, validator.New().Validate(request))
	})
}

func (s *ValidatorSuite) TestValidateReportsProgrammingMistakesAsInternal() {
	testcase.RunParallel(s.T(), map[string]any{
		"nil":          nil,
		"not a struct": "text",
	}, func(t *testing.T, request any) {
		err := validator.New().Validate(request)

		require.Error(t, err)
		assert.Equal(t, apperror.KindInternal, apperror.From(err).Kind)
	})
}
