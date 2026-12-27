package idempotency

import (
	"errors"
	"fmt"
	"net/http"
)

type Keys struct {
	header   string
	generate KeyFunc
}

func New(opts ...Option) (*Keys, error) {
	keys := &Keys{header: DefaultHeader, generate: randomKey}

	var errs []error
	for _, opt := range opts {
		errs = append(errs, opt(keys))
	}
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return keys, nil
}

func (k *Keys) CloneWithKey(req *http.Request) (*http.Request, error) {
	cloned := req.Clone(req.Context())
	if cloned.Header == nil {
		cloned.Header = make(http.Header)
	}

	key, err := k.resolve(cloned)
	if err != nil {
		return nil, fmt.Errorf("generate idempotency key: %w", err)
	}
	cloned.Header.Set(k.header, key)
	return cloned, nil
}

func (k *Keys) resolve(req *http.Request) (string, error) {
	if callerKey := req.Header.Get(k.header); callerKey != "" {
		return callerKey, nil
	}
	if redirectedKey := k.keySentBeforeRedirect(req); redirectedKey != "" {
		return redirectedKey, nil
	}

	generatedKey, err := k.generate(req)
	if err != nil {
		return "", err
	}
	if generatedKey == "" {
		return "", errors.New("key is empty")
	}
	return generatedKey, nil
}

func (k *Keys) keySentBeforeRedirect(req *http.Request) string {
	redirect := req.Response
	if redirect == nil || redirect.Request == nil {
		return ""
	}
	return redirect.Request.Header.Get(k.header)
}
