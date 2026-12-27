package validator

import (
	"reflect"
	"time"

	playground "github.com/go-playground/validator/v10"
)

func messageFor(violation playground.FieldError) string {
	switch violation.Tag() {
	case "required":
		return "is required"
	case "min":
		return limitMessage("at least", violation)
	case "max":
		return limitMessage("at most", violation)
	case "unique":
		return "must not contain duplicates"
	case "http_url":
		return "must be an http or https URL"
	case "email":
		return "must be an email address"
	case "e164":
		return "must be a phone number in international format, such as +6281234567890"
	case "uuid_rfc4122":
		return "must be a UUID"
	case "datetime":
		return dateMessage(violation.Param())
	default:
		return "is invalid"
	}
}

func limitMessage(bound string, violation playground.FieldError) string {
	switch violation.Kind() {
	case reflect.String:
		return "must have " + bound + " " + violation.Param() + " characters"
	case reflect.Slice, reflect.Array, reflect.Map:
		return "must have " + bound + " " + violation.Param() + " items"
	default:
		return "must be " + bound + " " + violation.Param()
	}
}

func dateMessage(layout string) string {
	if layout == time.DateOnly {
		return "must be a date formatted as YYYY-MM-DD"
	}
	return "must be a date and time formatted like " + layout
}
