package middleware

import "net/http"

// SecurityHeaders sets baseline security response headers on every response.
// This concern is intentionally kept separate from CORS (handled by corsx),
// which only deals with cross-origin access control.
func SecurityHeaders() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := w.Header()
			h.Set("X-Content-Type-Options", "nosniff")
			h.Set("X-Frame-Options", "SAMEORIGIN")
			h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
			// 'unsafe-inline' for scripts is required by existing inline onclick
			// handlers (templates/index.html, result.html). Remove once those are
			// migrated to external event listeners.
			h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; script-src 'self' 'unsafe-inline'")
			next.ServeHTTP(w, r)
		})
	}
}
