package config

import "time"

var (
	JWTSecret    = []byte("super-secret-key-change-me")
	ServerAddr   = ":8443"
	TLSCertFile  = "config/server.crt"
	TLSKeyFile   = "config/server.key"
	CSRFAuthKey  = []byte("32-byte-long-csrf-auth-secret-key!!!")
	CSRFHeader   = "X-CSRF-Token"
	CSRFField    = "csrf_token"
	CSRFCookie   = "csrf_token"
	CSRFSecure   = true
	TokenExpiry  = 12 * time.Hour
	ReadTimeout  = 15 * time.Second
	WriteTimeout = 15 * time.Second
	IdleTimeout  = 60 * time.Second
	LogFilePath  = "logs/app.log"
)
