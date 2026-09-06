package api

import (
	"net/http"
)

type CORS struct {
	AllowOrigins        []string
	AllowHeaders        []string
	AllowMethods        []string
	ContentType         string
	allowOriginPatterns []string
}

func AllowRequestsFrom(allowedOrigins ...string) http.HandlerFunc {
	_ = "STUB: not implemented"
	return *new(http.HandlerFunc)
}

func (c *CORS) isOriginAllowed(origin string) bool { _ = "STUB: not implemented"; return false }

func (c *CORS) generatePatterns() { _ = "STUB: not implemented"; return }

func (c *CORS) AllowedHeaders() string { _ = "STUB: not implemented"; return "" }

func (c *CORS) AllowedMethods() string { _ = "STUB: not implemented"; return "" }
