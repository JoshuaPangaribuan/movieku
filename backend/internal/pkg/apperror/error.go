package apperror

import "errors"

const (
	unclassifiedCode    = "INTERNAL_ERROR"
	unclassifiedMessage = "internal server error"
)

type FieldError struct {
	Field   string
	Message string
}

type Error struct {
	Kind    Kind
	Code    string
	Message string
	Fields  []FieldError
	cause   error
}

func (e *Error) Error() string {
	text := e.Code + ": " + e.Message
	if e.cause != nil {
		text += ": " + e.cause.Error()
	}
	return text
}

func (e *Error) Unwrap() error { return e.cause }

func (e *Error) WithCause(cause error) *Error {
	copied := *e
	copied.cause = cause
	return &copied
}

func (e *Error) WithFields(fields []FieldError) *Error {
	copied := *e
	copied.Fields = fields
	return &copied
}

func From(err error) *Error {
	var classified *Error
	if errors.As(err, &classified) {
		return classified
	}
	return Internal(unclassifiedCode, unclassifiedMessage).WithCause(err)
}
