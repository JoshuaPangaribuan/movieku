package retry

import (
	"net/http"

	"github.com/failsafe-go/failsafe-go"
	"github.com/failsafe-go/failsafe-go/retrypolicy"
)

func NewPolicy(cfg Config) (failsafe.Policy[*http.Response], error) {
	cfg = cfg.withDefaults()
	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return retrypolicy.NewBuilder[*http.Response]().
		HandleIf(cfg.shouldRetry).
		WithMaxRetries(cfg.MaxRetries).
		WithDelayFunc(cfg.delayBeforeRetry).
		ReturnLastFailure().
		Build(), nil
}
