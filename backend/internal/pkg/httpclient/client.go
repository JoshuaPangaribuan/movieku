package httpclient

import (
	"errors"
	"fmt"
	"net/http"
	"time"
)

const DefaultTimeout = 30 * time.Second

func New(opts ...Option) (*http.Client, error) {
	o := options{timeout: DefaultTimeout, transport: newDefaultTransport()}

	var errs []error
	for _, opt := range opts {
		errs = append(errs, opt(&o))
	}
	if err := errors.Join(errs...); err != nil {
		return nil, fmt.Errorf("httpclient: %w", err)
	}

	return &http.Client{Timeout: o.timeout, Transport: newTransport(o)}, nil
}

func newDefaultTransport() http.RoundTripper {
	if t, ok := http.DefaultTransport.(*http.Transport); ok {
		return t.Clone()
	}
	return http.DefaultTransport
}
