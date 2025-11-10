module drone-ops

go 1.25

require (
	github.com/go-playground/validator/v10 v10.27.0
	github.com/golang-jwt/jwt/v5 v5.3.0
	github.com/gorilla/csrf v0.0.0
	github.com/gorilla/mux v0.0.0
	golang.org/x/crypto v0.43.0
)

require (
	github.com/gabriel-vasile/mimetype v1.4.8 // indirect
	github.com/go-playground/locales v0.14.1 // indirect
	github.com/go-playground/universal-translator v0.18.1 // indirect
	github.com/leodido/go-urn v1.4.0 // indirect
	golang.org/x/net v0.45.0 // indirect
	golang.org/x/sys v0.37.0 // indirect
	golang.org/x/text v0.30.0 // indirect
)

replace github.com/gorilla/csrf => ./thirdparty/github.com/gorilla/csrf

replace github.com/gorilla/mux => ./thirdparty/github.com/gorilla/mux
