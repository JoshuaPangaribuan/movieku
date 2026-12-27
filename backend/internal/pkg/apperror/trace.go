package apperror

import (
	"errors"
	"runtime"
)

type traced struct {
	error
	origin uintptr
}

func (t *traced) Unwrap() error { return t.error }

func Trace(err error) error {
	if err == nil {
		return nil
	}
	if _, alreadyTraced := Origin(err); alreadyTraced {
		return err
	}
	const skipCallersAndTrace = 2
	var caller [1]uintptr
	runtime.Callers(skipCallersAndTrace, caller[:])
	return &traced{error: err, origin: caller[0]}
}

func Origin(err error) (uintptr, bool) {
	found, ok := errors.AsType[*traced](err)
	if !ok {
		return 0, false
	}
	return found.origin, true
}
