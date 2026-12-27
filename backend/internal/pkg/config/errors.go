package config

import "errors"

var (
	ErrNotFound    = errors.New("not found")
	ErrInvalidType = errors.New("invalid type")
	ErrUnavailable = errors.New("provider unavailable")
)
