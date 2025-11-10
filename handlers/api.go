package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/go-playground/validator/v10"

	"drone-ops/store"
)

// API aggregates shared dependencies for HTTP handlers.
type API struct {
	store    *store.Store
	validate *validator.Validate
	logger   *slog.Logger
}

// NewAPI constructs a new API instance.
func NewAPI(store *store.Store, validate *validator.Validate, logger *slog.Logger) *API {
	return &API{store: store, validate: validate, logger: logger}
}

func (a *API) respondJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if payload == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		a.logger.Error("failed to encode response", slog.Any("error", err))
	}
}

func (a *API) respondError(w http.ResponseWriter, status int, message string) {
	a.respondJSON(w, status, map[string]string{"error": message})
}
