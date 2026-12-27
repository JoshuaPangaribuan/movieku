package idempotency

import "strings"

const headerNameSymbols = "!#$%&'*+-.^_`|~"

func isHeaderName(name string) bool {
	for _, c := range name {
		if !isAlphanumeric(c) && !strings.ContainsRune(headerNameSymbols, c) {
			return false
		}
	}
	return name != ""
}

func isAlphanumeric(c rune) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9'
}
