package breaker

import (
	"net/http"

	"github.com/failsafe-go/failsafe-go"
	"github.com/failsafe-go/failsafe-go/circuitbreaker"
)

func NewPolicy(cfg Config) (failsafe.Policy[*http.Response], error) {
	cfg = cfg.withDefaults()
	if err := cfg.validate(); err != nil {
		return nil, err
	}

	var breaker circuitbreaker.CircuitBreaker[*http.Response]
	breaker = circuitbreaker.NewBuilder[*http.Response]().
		HandleIf(func(resp *http.Response, err error) bool {
			return isFailure(resp, err, breaker.IsHalfOpen())
		}).
		WithFailureRateThreshold(cfg.FailureRate, cfg.MinAttempts, cfg.Window).
		WithDelay(cfg.OpenDuration).
		WithSuccessThreshold(cfg.TrialAttempts).
		Build()
	return breaker, nil
}
