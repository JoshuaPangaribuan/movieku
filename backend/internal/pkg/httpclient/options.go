package httpclient

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/failsafe-go/failsafe-go"
	failsafetimeout "github.com/failsafe-go/failsafe-go/timeout"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpclient/breaker"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpclient/idempotency"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpclient/retry"
)

const DefaultIdempotencyHeader = idempotency.DefaultHeader

type (
	RetryConfig       = retry.Config
	BreakerConfig     = breaker.Config
	IdempotencyOption = idempotency.Option
)

type Option func(*options) error

type options struct {
	timeout         time.Duration
	transport       http.RoundTripper
	idempotencyKeys *idempotency.Keys
	retry           failsafe.Policy[*http.Response]
	breaker         failsafe.Policy[*http.Response]
	attemptTimeout  failsafe.Policy[*http.Response]
}

func WithTimeout(d time.Duration) Option {
	return func(o *options) error {
		if d <= 0 {
			return fmt.Errorf("timeout must be positive, got %s", d)
		}
		o.timeout = d
		return nil
	}
}

func WithAttemptTimeout(d time.Duration) Option {
	return func(o *options) error {
		if d <= 0 {
			return fmt.Errorf("attempt timeout must be positive, got %s", d)
		}
		o.attemptTimeout = failsafetimeout.New[*http.Response](d)
		return nil
	}
}

func WithTransport(rt http.RoundTripper) Option {
	return func(o *options) error {
		if rt == nil {
			return errors.New("transport must not be nil")
		}
		o.transport = rt
		return nil
	}
}

func WithRetry(cfg RetryConfig) Option {
	return func(o *options) (err error) {
		o.retry, err = retry.NewPolicy(cfg)
		return err
	}
}

func WithCircuitBreaker(cfg BreakerConfig) Option {
	return func(o *options) (err error) {
		o.breaker, err = breaker.NewPolicy(cfg)
		return err
	}
}

func WithIdempotencyKey(opts ...IdempotencyOption) Option {
	return func(o *options) (err error) {
		o.idempotencyKeys, err = idempotency.New(opts...)
		return err
	}
}

func IdempotencyHeader(name string) IdempotencyOption {
	return idempotency.WithHeader(name)
}

func IdempotencyKeyFunc(generate func(*http.Request) (string, error)) IdempotencyOption {
	return idempotency.WithKeyFunc(generate)
}
