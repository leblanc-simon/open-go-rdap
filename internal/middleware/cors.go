package middleware

import (
	"net/http"

	"leblanc.io/open-go-base/appconf"
	"leblanc.io/open-go-base/corsx"
)

// CORS returns a CORS middleware backed by open-go-base/corsx.
//
// When origin is empty, CORS is disabled (no Access-Control-* headers are
// emitted), matching the previous behaviour. Otherwise the single configured
// origin is allowed for the GET method only (the service is read-only), with
// the Accept and Content-Type request headers.
func CORS(origin string) Middleware {
	if origin == "" {
		return func(next http.Handler) http.Handler { return next }
	}
	return corsx.Middleware(appconf.CORS{
		AllowedOrigins: []string{origin},
		AllowedMethods: []string{http.MethodGet, http.MethodOptions},
		AllowedHeaders: []string{"Accept", "Content-Type"},
	})
}
