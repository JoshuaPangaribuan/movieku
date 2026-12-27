package resilience

import (
	"net/http"

	"github.com/failsafe-go/failsafe-go"
	"github.com/failsafe-go/failsafe-go/failsafehttp"
)

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func NewRoundTripper(base http.RoundTripper, outermostFirst ...failsafe.Policy[*http.Response]) http.RoundTripper {
	if len(outermostFirst) == 0 {
		return base
	}

	sendAttempt := roundTripperFunc(func(req *http.Request) (*http.Response, error) {
		resp, err := base.RoundTrip(shallowCopy(req))
		if err != nil {
			return nil, exposeContextError(req.Context(), err)
		}
		return resp, nil
	})
	resilient := failsafehttp.NewRoundTripper(sendAttempt, outermostFirst...)

	return roundTripperFunc(func(req *http.Request) (*http.Response, error) {
		return resilient.RoundTrip(copyWithNonSeekableBody(req))
	})
}
