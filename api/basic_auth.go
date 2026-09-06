package api

import (
	"net/http"
)

func BasicAuth(username, password string) http.HandlerFunc {
	_ = "STUB: not implemented"
	return *new(http.HandlerFunc)
}

func secureCompare(given string, actual string) bool {
	_ = "STUB: not implemented"
	//nolint:gosec // TODO: fix later
	return false
}
