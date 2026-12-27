package config

import (
	"fmt"
	"io"
)

const redacted = "[REDACTED]"

type SecretValue struct {
	value *string
}

func NewSecretValue(value string) SecretValue {
	return SecretValue{value: &value}
}

func (s SecretValue) Reveal() string {
	if s.value == nil {
		return ""
	}
	return *s.value
}

func (s SecretValue) IsEmpty() bool { return s.Reveal() == "" }

func (s SecretValue) String() string { return redacted }

func (s SecretValue) Format(f fmt.State, _ rune) { _, _ = io.WriteString(f, redacted) }

func (s SecretValue) MarshalText() ([]byte, error) { return []byte(redacted), nil }
