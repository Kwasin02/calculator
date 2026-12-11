package httpapi

import "net/http"

// withCORS lets a browser page served from allowedOrigin call this API.
//
// Browsers send a preflight OPTIONS request before a cross-origin POST with
// Content-Type: application/json. We answer every preflight with 204 here, but
// we add the Access-Control-Allow-* headers only for the allowed origin.
// Without those headers the browser itself blocks the real request.
func withCORS(allowedOrigin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		allowed := origin != "" && origin == allowedOrigin

		if origin != "" {
			// The response depends on Origin, so caches must key on it.
			w.Header().Add("Vary", "Origin")
		}
		if allowed {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		}

		isPreflight := r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != ""
		if isPreflight {
			if allowed {
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
				w.Header().Set("Access-Control-Max-Age", "600")
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
