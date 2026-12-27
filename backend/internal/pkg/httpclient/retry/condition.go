package retry

import (
	"context"
	"crypto/tls"
	"errors"
	"net/http"

	"github.com/failsafe-go/failsafe-go/circuitbreaker"
)

func (c Config) shouldRetry(resp *http.Response, err error) bool {
	if err != nil {
		return isRetryableError(err)
	}
	requestedWait, _ := retryAfter(resp)
	return isRetryableStatus(resp.StatusCode) && requestedWait <= c.MaxDelay
}

func isRetryableError(err error) bool {
	var untrustedCertificate *tls.CertificateVerificationError
	return !errors.Is(err, context.Canceled) &&
		!errors.Is(err, circuitbreaker.ErrOpen) &&
		!errors.As(err, &untrustedCertificate)
}

func isRetryableStatus(status int) bool {
	switch status {
	case http.StatusTooManyRequests:
		return true
	case http.StatusNotImplemented:
		return false
	default:
		return status >= http.StatusInternalServerError
	}
}
