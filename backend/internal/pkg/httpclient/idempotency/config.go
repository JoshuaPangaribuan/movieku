package idempotency

import (
	"crypto/rand"
	"errors"
	"fmt"
	"net/http"
)

const DefaultHeader = "Idempotency-Key"

type KeyFunc func(*http.Request) (string, error)

type Option func(*Keys) error

func WithHeader(name string) Option {
	return func(k *Keys) error {
		if !isHeaderName(name) {
			return fmt.Errorf("invalid idempotency header name %q", name)
		}
		k.header = name
		return nil
	}
}

func WithKeyFunc(generate KeyFunc) Option {
	return func(k *Keys) error {
		if generate == nil {
			return errors.New("idempotency key func must not be nil")
		}
		k.generate = generate
		return nil
	}
}

func randomKey(*http.Request) (string, error) {
	return rand.Text(), nil
}
