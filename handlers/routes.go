package handlers

import (
	"net/http"

	"github.com/gorilla/mux"
)

// RegisterRoutes wires every API endpoint onto the supplied router.
func (a *API) RegisterRoutes(r *mux.Router) {
	r.HandleFunc("/api/ping", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("{\"message\":\"pong\"}"))
	}).Methods(http.MethodGet).Name("ping")

	a.RegisterAuthRoutes(r)
	a.RegisterDroneRoutes(r)
	a.RegisterMissionRoutes(r)
	a.RegisterFlightLogRoutes(r)
	a.RegisterUserRoutes(r)
}
