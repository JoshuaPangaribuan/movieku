package validator

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	playground "github.com/go-playground/validator/v10"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
)

type Validator interface {
	Validate(request any) error
}

var (
	errValidationFailed = apperror.Invalid("VALIDATION_FAILED", "request is invalid")
	requestNameTags     = []string{"json", "path", "query"}
)

type playgroundValidator struct {
	engine *playground.Validate
}

func New() Validator {
	engine := playground.New(playground.WithRequiredStructEnabled())
	engine.RegisterTagNameFunc(nameInRequest)
	return &playgroundValidator{engine: engine}
}

func (v *playgroundValidator) Validate(request any) error {
	err := v.engine.Struct(request)
	if err == nil {
		return nil
	}
	var violations playground.ValidationErrors
	if !errors.As(err, &violations) {
		return apperror.Trace(fmt.Errorf("validate %T: %w", request, err))
	}

	root := reflect.Indirect(reflect.ValueOf(request)).Type().Name() + "."
	fields := make([]apperror.FieldError, 0, len(violations))
	for _, violation := range violations {
		fields = append(fields, apperror.FieldError{
			Field:   strings.TrimPrefix(violation.Namespace(), root),
			Message: messageFor(violation),
		})
	}
	return apperror.Trace(errValidationFailed.WithFields(fields))
}

func nameInRequest(field reflect.StructField) string {
	for _, tag := range requestNameTags {
		name, _, _ := strings.Cut(field.Tag.Get(tag), ",")
		if name != "" && name != "-" {
			return name
		}
	}
	return field.Name
}
