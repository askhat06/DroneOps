package middleware

import (
	"net/http"

	"github.com/gorilla/csrf"
)

// CSRFTokenInjector exposes the CSRF token via response headers for safe HTTP methods.
func CSRFTokenInjector(headerName string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodGet, http.MethodHead, http.MethodOptions:
				token := csrf.Token(r)
				if token != "" {
					w.Header().Set(headerName, token)
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}
