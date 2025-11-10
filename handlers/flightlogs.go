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

type flightLogPayload struct {
	MissionID   int        `json:"mission_id" validate:"required,gt=0"`
	PilotID     int        `json:"pilot_id" validate:"required,gt=0"`
	DroneID     int        `json:"drone_id" validate:"required,gt=0"`
	DurationHrs float64    `json:"duration_hours" validate:"required,gt=0"`
	Notes       string     `json:"notes" validate:"omitempty,max=500"`
	Date        *time.Time `json:"date"`
}

type flightLogFilter struct {
	PilotID   string `validate:"omitempty,numeric"`
	MissionID string `validate:"omitempty,numeric"`
	From      string `validate:"omitempty,datetime=2006-01-02"`
	To        string `validate:"omitempty,datetime=2006-01-02"`
}

// RegisterFlightLogRoutes configures flight log endpoints.
func (a *API) RegisterFlightLogRoutes(r *mux.Router) {
	r.HandleFunc("/api/flightlogs", a.listFlightLogs).Methods(http.MethodGet).Name("list_flightlogs")

	auth := r.PathPrefix("/api/flightlogs").Subrouter()
	auth.Use(middleware.AuthRequired())

	auth.Handle("",
		middleware.Chain(http.HandlerFunc(a.createFlightLog), middleware.RequireRole(models.RolePilot)),
	).Methods(http.MethodPost).Name("create_flightlog")

	auth.Handle("/{id}",
		middleware.Chain(http.HandlerFunc(a.updateFlightLog), middleware.RequireRole(models.RolePilot)),
	).Methods(http.MethodPut).Name("update_flightlog")

	auth.Handle("/{id}",
		middleware.Chain(http.HandlerFunc(a.deleteFlightLog), middleware.RequireRole(models.RoleAdmin)),
	).Methods(http.MethodDelete).Name("delete_flightlog")
}

func (a *API) listFlightLogs(w http.ResponseWriter, r *http.Request) {
	filter := flightLogFilter{
		PilotID:   r.URL.Query().Get("pilot_id"),
		MissionID: r.URL.Query().Get("mission_id"),
		From:      r.URL.Query().Get("from"),
		To:        r.URL.Query().Get("to"),
	}
	if err := a.validate.Struct(filter); err != nil {
		a.respondError(w, http.StatusBadRequest, validationMessage(err))
		return
	}

	filterMap := map[string]string{}
	if filter.PilotID != "" {
		filterMap["pilot_id"] = filter.PilotID
	}
	if filter.MissionID != "" {
		filterMap["mission_id"] = filter.MissionID
	}
	if filter.From != "" {
		filterMap["from"] = filter.From
	}
	if filter.To != "" {
		filterMap["to"] = filter.To
	}

	a.respondJSON(w, http.StatusOK, a.store.ListFlightLogs(filterMap))
}

func (a *API) createFlightLog(w http.ResponseWriter, r *http.Request) {
	var payload flightLogPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		a.respondError(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	if err := a.validate.Struct(payload); err != nil {
		a.respondError(w, http.StatusBadRequest, validationMessage(err))
		return
	}

	created := a.store.CreateFlightLog(toFlightLogModel(payload, 0))
	a.respondJSON(w, http.StatusCreated, created)
}

func (a *API) updateFlightLog(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		a.respondError(w, http.StatusBadRequest, "invalid id")
		return
	}

	var payload flightLogPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		a.respondError(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	if err := a.validate.Struct(payload); err != nil {
		a.respondError(w, http.StatusBadRequest, validationMessage(err))
		return
	}

	updated, ok := a.store.UpdateFlightLog(id, toFlightLogModel(payload, id))
	if !ok {
		a.respondError(w, http.StatusNotFound, "flight log not found")
		return
	}
	a.respondJSON(w, http.StatusOK, updated)
}

func (a *API) deleteFlightLog(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		a.respondError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if !a.store.DeleteFlightLog(id) {
		a.respondError(w, http.StatusNotFound, "flight log not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func toFlightLogModel(payload flightLogPayload, id int) models.FlightLog {
	log := models.FlightLog{
		ID:          id,
		MissionID:   payload.MissionID,
		PilotID:     payload.PilotID,
		DroneID:     payload.DroneID,
		DurationHrs: payload.DurationHrs,
		Notes:       payload.Notes,
	}
	if payload.Date != nil {
		log.Date = *payload.Date
	}
	return log
}
