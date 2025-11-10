package main

import (
	"errors"
	"expvar"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"drone-ops/config"
	"drone-ops/handlers"
	"drone-ops/middleware"
	"drone-ops/monitoring"
	"drone-ops/store"

	"github.com/go-playground/validator/v10"
	"github.com/gorilla/csrf"
	"github.com/gorilla/mux"
)

func main() {
	if err := os.MkdirAll(filepath.Dir(config.LogFilePath), 0o755); err != nil {
		panic(err)
	}

	logger, cleanup, err := newLogger()
	if err != nil {
		panic(err)
	}
	defer func() { _ = cleanup() }()

	store := store.NewStore()
	validate := validator.New()
	api := handlers.NewAPI(store, validate, logger)

	router := mux.NewRouter()
	api.RegisterRoutes(router)

	router.Handle("/metrics", monitoring.Handler()).Methods(http.MethodGet).Name("metrics")
	router.Handle("/debug/vars", expvar.Handler()).Methods(http.MethodGet).Name("debug_vars")

	router.Use(middleware.Recovery(logger))
	router.Use(middleware.SecurityHeaders())
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.Metrics())
	router.Use(middleware.RequestLogger(logger))

	csrfMiddleware := csrf.Protect(
		config.CSRFAuthKey,
		csrf.RequestHeader(config.CSRFHeader),
		csrf.FieldName(config.CSRFField),
		csrf.CookieName(config.CSRFCookie),
		csrf.Secure(config.CSRFSecure),
		csrf.HttpOnly(true),
		csrf.ErrorHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"error":"invalid csrf token"}`))
		})),
	)
	router.Use(csrfMiddleware)
	router.Use(middleware.CSRFTokenInjector(config.CSRFHeader))

	srv := &http.Server{
		Addr:         config.ServerAddr,
		Handler:      router,
		ReadTimeout:  config.ReadTimeout,
		WriteTimeout: config.WriteTimeout,
		IdleTimeout:  config.IdleTimeout,
	}

	logger.Info("server starting", "addr", config.ServerAddr)
	if err := srv.ListenAndServeTLS(config.TLSCertFile, config.TLSKeyFile); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("server failed", "error", err)
	}
}

func newLogger() (*slog.Logger, func() error, error) {
	writer, err := newRotatingWriter(config.LogFilePath, 10<<20, 5)
	if err != nil {
		return nil, nil, err
	}
	handler := slog.NewJSONHandler(io.MultiWriter(os.Stdout, writer), &slog.HandlerOptions{Level: slog.LevelInfo})
	logger := slog.New(handler)
	return logger, writer.Close, nil
}

type rotatingWriter struct {
	path       string
	maxSize    int64
	maxBackups int
	mu         sync.Mutex
	file       *os.File
}

func newRotatingWriter(path string, maxSize int64, maxBackups int) (*rotatingWriter, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}
	return &rotatingWriter{path: path, maxSize: maxSize, maxBackups: maxBackups, file: file}, nil
}

func (w *rotatingWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.file == nil {
		var err error
		w.file, err = os.OpenFile(w.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			return 0, err
		}
	}

	info, err := w.file.Stat()
	if err == nil && info.Size()+int64(len(p)) > w.maxSize {
		if err := w.rotate(); err != nil {
			return 0, err
		}
	}
	return w.file.Write(p)
}

func (w *rotatingWriter) rotate() error {
	if w.file != nil {
		_ = w.file.Close()
		w.file = nil
	}
	for i := w.maxBackups - 1; i >= 0; i-- {
		src := w.path
		if i > 0 {
			src = fmt.Sprintf("%s.%d", w.path, i)
		}
		if _, err := os.Stat(src); err == nil {
			dst := fmt.Sprintf("%s.%d", w.path, i+1)
			_ = os.Rename(src, dst)
		}
	}
	file, err := os.OpenFile(w.path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	w.file = file
	return nil
}

func (w *rotatingWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.file != nil {
		err := w.file.Close()
		w.file = nil
		return err
	}
	return nil
}
