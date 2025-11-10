package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"

	"drone-ops/middleware"
	"drone-ops/models"
)

type dronePayload struct {
	Name            string             `json:"name" validate:"required"`
	SerialNumber    string             `json:"serial_number" validate:"required"`
	Status          models.DroneStatus `json:"status" validate:"required,oneof=active maintenance retired"`
	TotalFlightHrs  float64            `json:"total_flight_hours" validate:"gte=0"`
	LastServiceDate *time.Time         `json:"last_service_date"`
}

// RegisterDroneRoutes wires drone CRUD endpoints.
func (a *API) RegisterDroneRoutes(r *mux.Router) {
	r.HandleFunc("/api/drones", a.listDrones).Methods(http.MethodGet).Name("list_drones")

	auth := r.PathPrefix("/api/drones").Subrouter()
	auth.Use(middleware.AuthRequired())

	auth.Handle("",
		middleware.Chain(http.HandlerFunc(a.createDrone), middleware.RequireRole(models.RoleAdmin)),
	).Methods(http.MethodPost).Name("create_drone")

	auth.Handle("/{id}",
		middleware.Chain(http.HandlerFunc(a.updateDrone), middleware.RequireRole(models.RoleAdmin)),
	).Methods(http.MethodPut).Name("update_drone")

	auth.Handle("/{id}",
		middleware.Chain(http.HandlerFunc(a.deleteDrone), middleware.RequireRole(models.RoleAdmin)),
	).Methods(http.MethodDelete).Name("delete_drone")
}

func (a *API) listDrones(w http.ResponseWriter, r *http.Request) {
	a.respondJSON(w, http.StatusOK, a.store.ListDrones())
}

func (a *API) createDrone(w http.ResponseWriter, r *http.Request) {
	var payload dronePayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		a.respondError(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	if err := a.validate.Struct(payload); err != nil {
		a.respondError(w, http.StatusBadRequest, validationMessage(err))
		return
	}

	drone := toDroneModel(payload, 0)
	created := a.store.CreateDrone(drone)
	a.respondJSON(w, http.StatusCreated, created)
}

func (a *API) updateDrone(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		a.respondError(w, http.StatusBadRequest, "invalid id")
		return
	}

	var payload dronePayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		a.respondError(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	if err := a.validate.Struct(payload); err != nil {
		a.respondError(w, http.StatusBadRequest, validationMessage(err))
		return
	}

	updated, ok := a.store.UpdateDrone(id, toDroneModel(payload, id))
	if !ok {
		a.respondError(w, http.StatusNotFound, "drone not found")
		return
	}
	a.respondJSON(w, http.StatusOK, updated)
}

func (a *API) deleteDrone(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		a.respondError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if !a.store.DeleteDrone(id) {
		a.respondError(w, http.StatusNotFound, "drone not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func toDroneModel(payload dronePayload, id int) models.Drone {
	drone := models.Drone{
		ID:             id,
		Name:           payload.Name,
		SerialNumber:   payload.SerialNumber,
		Status:         payload.Status,
		TotalFlightHrs: payload.TotalFlightHrs,
	}
	if payload.LastServiceDate != nil {
		drone.LastServiceDate = *payload.LastServiceDate
	}
	return drone
}
