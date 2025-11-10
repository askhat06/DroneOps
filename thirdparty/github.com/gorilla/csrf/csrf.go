package csrf

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"net/http"
	"time"
)

type option func(*config)

type config struct {
	headerName   string
	fieldName    string
	cookieName   string
	secure       bool
	httpOnly     bool
	errorHandler http.Handler
}

type tokenKey struct{}

// Protect returns middleware that enforces CSRF token validation.
func Protect(authKey []byte, opts ...option) func(http.Handler) http.Handler {
	cfg := defaultConfig()
	for _, opt := range opts {
		opt(cfg)
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := tokenFromCookie(r, cfg.cookieName)
			if token == "" {
				token = generateToken(authKey)
			}
			setTokenCookie(w, cfg.cookieName, token, cfg.secure, cfg.httpOnly)

			if isUnsafeMethod(r.Method) {
				provided := r.Header.Get(cfg.headerName)
				if provided == "" && cfg.fieldName != "" {
					if err := r.ParseForm(); err == nil {
						provided = r.Form.Get(cfg.fieldName)
					}
				}
				if provided == "" || subtle.ConstantTimeCompare([]byte(provided), []byte(token)) != 1 {
					cfg.errorHandler.ServeHTTP(w, r)
					return
				}
			}

			ctx := context.WithValue(r.Context(), tokenKey{}, token)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// Token retrieves the CSRF token associated with the request.
func Token(r *http.Request) string {
	if token, ok := r.Context().Value(tokenKey{}).(string); ok {
		return token
	}
	return ""
}

// RequestHeader overrides the HTTP header inspected for the token.
func RequestHeader(name string) option {
	return func(cfg *config) { cfg.headerName = name }
}

// FieldName sets the form field inspected for the token when the header is absent.
func FieldName(name string) option {
	return func(cfg *config) { cfg.fieldName = name }
}

// CookieName customizes the cookie storing the token.
func CookieName(name string) option {
	return func(cfg *config) { cfg.cookieName = name }
}

// Secure toggles the cookie Secure attribute.
func Secure(flag bool) option {
	return func(cfg *config) { cfg.secure = flag }
}

// HttpOnly toggles the cookie HttpOnly attribute.
func HttpOnly(flag bool) option {
	return func(cfg *config) { cfg.httpOnly = flag }
}

// ErrorHandler supplies a custom handler invoked on token validation failure.
func ErrorHandler(h http.Handler) option {
	return func(cfg *config) { cfg.errorHandler = h }
}

func defaultConfig() *config {
	return &config{
		headerName: "X-CSRF-Token",
		fieldName:  "",
		cookieName: "csrf_token",
		secure:     true,
		httpOnly:   true,
		errorHandler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, http.StatusText(http.StatusForbidden), http.StatusForbidden)
		}),
	}
}

func tokenFromCookie(r *http.Request, name string) string {
	cookie, err := r.Cookie(name)
	if err != nil {
		return ""
	}
	return cookie.Value
}

func generateToken(_ []byte) string {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(buf)
}

func setTokenCookie(w http.ResponseWriter, name, token string, secure, httpOnly bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    token,
		Path:     "/",
		HttpOnly: httpOnly,
		Secure:   secure,
		SameSite: http.SameSiteStrictMode,
		Expires:  time.Now().Add(24 * time.Hour),
	})
}

func isUnsafeMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return false
	default:
		return true
	}
}
