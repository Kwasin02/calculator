// Package httpapi exposes the calculator over a JSON REST API.
package httpapi

import (
	"log/slog"
	"net/http"
)

// NewHandler builds the full HTTP handler: routes wrapped in CORS.
//
// It uses Go 1.22+ ServeMux patterns ("METHOD /path/{wildcard}"). When several
// patterns match, the most specific one wins, so a pattern with a method beats
// the same path without one. That lets us send a JSON 405 instead of the
// mux's built-in plain-text one.
func NewHandler(allowedOrigin string, logger *slog.Logger) http.Handler {
	h := &handler{logger: logger}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", h.health) // GET patterns also match HEAD
	mux.HandleFunc("/health", h.methodNotAllowed("GET, HEAD"))

	mux.HandleFunc("POST /api/v1/{operation}", h.calculate)
	mux.HandleFunc("/api/v1/{operation}", h.methodNotAllowed("POST"))

	mux.HandleFunc("/", h.notFound)

	return withCORS(allowedOrigin, mux)
}
