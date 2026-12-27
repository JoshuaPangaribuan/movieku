package httpserver

import "slices"

type Middleware func(next Handler) Handler

func Chain(handler Handler, outermostFirst ...Middleware) Handler {
	for _, wrap := range slices.Backward(outermostFirst) {
		handler = wrap(handler)
	}
	return handler
}
