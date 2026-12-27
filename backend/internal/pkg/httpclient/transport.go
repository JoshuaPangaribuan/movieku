package httpclient

import (
	"net/http"

	"github.com/failsafe-go/failsafe-go"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpclient/idempotency"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpclient/resilience"
)

type transport struct {
	base            http.RoundTripper
	idempotencyKeys *idempotency.Keys
	withoutRetry    http.RoundTripper
	withRetry       http.RoundTripper
}

func newTransport(o options) *transport {
	var sharedPolicies []failsafe.Policy[*http.Response]
	if o.breaker != nil {
		sharedPolicies = append(sharedPolicies, o.breaker)
	}
	if o.attemptTimeout != nil {
		sharedPolicies = append(sharedPolicies, o.attemptTimeout)
	}

	t := &transport{
		base:            o.transport,
		idempotencyKeys: o.idempotencyKeys,
		withoutRetry:    resilience.NewRoundTripper(o.transport, sharedPolicies...),
	}
	t.withRetry = t.withoutRetry
	if o.retry != nil {
		retryOutermost := append([]failsafe.Policy[*http.Response]{o.retry}, sharedPolicies...)
		t.withRetry = resilience.NewRoundTripper(o.transport, retryOutermost...)
	}
	return t
}

func (t *transport) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.send(req)
	if err != nil {
		return nil, translateError(err)
	}
	return resp, nil
}

func (t *transport) send(req *http.Request) (*http.Response, error) {
	if idempotency.IsIdempotentMethod(req.Method) {
		return t.withRetry.RoundTrip(req)
	}
	if t.idempotencyKeys == nil {
		return t.withoutRetry.RoundTrip(req)
	}

	keyed, err := t.idempotencyKeys.CloneWithKey(req)
	if err != nil {
		closeBody(req)
		return nil, err
	}
	return t.withRetry.RoundTrip(keyed)
}

func (t *transport) CloseIdleConnections() {
	if c, ok := t.base.(interface{ CloseIdleConnections() }); ok {
		c.CloseIdleConnections()
	}
}

func closeBody(req *http.Request) {
	if req.Body != nil {
		_ = req.Body.Close()
	}
}
