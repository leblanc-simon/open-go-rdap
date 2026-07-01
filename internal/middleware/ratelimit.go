package middleware

import (
	"fmt"
	"net/http"
	"strings"

	"leblanc.io/open-go-base/i18n"
	"leblanc.io/open-go-base/ratelimit"
)

// NewRateLimiter builds a per-client rate-limiting middleware backed by the
// shared open-go-base limiter. The base component handles the token accounting
// and the secure client-IP resolution (X-Forwarded-For / X-Real-IP are only
// honoured behind a trusted proxy).
//
// Two project-specific behaviours are layered on top:
//   - requests to /static/ bypass the quota, so assets shared across a page do
//     not exhaust the budget;
//   - exceeding the limit returns a localized JSON 429 (negotiated from the
//     ?lang= query parameter then the Accept-Language header, via bundle).
func NewRateLimiter(ratePerMinute int, trustedProxies []string, bundle *i18n.Bundle) (Middleware, error) {
	limiter, err := ratelimit.New(ratePerMinute, trustedProxies,
		ratelimit.WithLimitHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			loc := bundle.FromRequest(r)
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusTooManyRequests)
			fmt.Fprintf(w, `{"error":%q}`, loc.T("error.rate_limit"))
		})),
	)
	if err != nil {
		return nil, err
	}

	return func(next http.Handler) http.Handler {
		limited := limiter.Middleware(next)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/static/") {
				next.ServeHTTP(w, r)
				return
			}
			limited.ServeHTTP(w, r)
		})
	}, nil
}
