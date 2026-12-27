package idempotency

import "net/http"

const unsetMethodMeaningGet = ""

func IsIdempotentMethod(method string) bool {
	switch method {
	case unsetMethodMeaningGet,
		http.MethodGet,
		http.MethodHead,
		http.MethodOptions,
		http.MethodTrace,
		http.MethodPut,
		http.MethodDelete:
		return true
	default:
		return false
	}
}
