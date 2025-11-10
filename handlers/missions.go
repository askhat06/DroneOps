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

type missionPayload struct {
	Title           string               `json:"title" validate:"required"`
	Description     string               `json:"description" validate:"required"`
	Location        string               `json:"location" validate:"required"`
	ScheduledDate   *time.Time           `json:"scheduled_date"`
	Status          models.MissionStatus `json:"status" validate:"required,oneof=planned in_progress completed"`
	AssignedPilotID int                  `json:"assigned_pilot_id" validate:"required,gt=0"`
	AssignedDroneID int                  `json:"assigned_drone_id" validate:"required,gt=0"`
}

// RegisterMissionRoutes configures mission endpoints.
func (a *API) RegisterMissionRoutes(r *mux.Router) {
	r.HandleFunc("/api/missions", a.listMissions).Methods(http.MethodGet).Name("list_missions")

	auth := r.PathPrefix("/api/missions").Subrouter()
	auth.Use(middleware.AuthRequired())

	auth.Handle("",
		middleware.Chain(http.HandlerFunc(a.createMission), middleware.RequireRole(models.RoleAdmin, models.RoleDispatcher)),
	).Methods(http.MethodPost).Name("create_mission")

	auth.Handle("/{id}",
		middleware.Chain(http.HandlerFunc(a.updateMission), middleware.RequireRole(models.RoleAdmin, models.RoleDispatcher)),
	).Methods(http.MethodPut).Name("update_mission")

	auth.Handle("/{id}",
		middleware.Chain(http.HandlerFunc(a.deleteMission), middleware.RequireRole(models.RoleAdmin)),
	).Methods(http.MethodDelete).Name("delete_mission")
}

func (a *API) listMissions(w http.ResponseWriter, r *http.Request) {
	a.respondJSON(w, http.StatusOK, a.store.ListMissions())
}

func (a *API) createMission(w http.ResponseWriter, r *http.Request) {
	var payload missionPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		a.respondError(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	if err := a.validate.Struct(payload); err != nil {
		a.respondError(w, http.StatusBadRequest, validationMessage(err))
		return
	}

	mission := toMissionModel(payload, 0)
	created := a.store.CreateMission(mission)
	a.respondJSON(w, http.StatusCreated, created)
}

func (a *API) updateMission(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		a.respondError(w, http.StatusBadRequest, "invalid id")
		return
	}

	var payload missionPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		a.respondError(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	if err := a.validate.Struct(payload); err != nil {
		a.respondError(w, http.StatusBadRequest, validationMessage(err))
		return
	}

	updated, ok := a.store.UpdateMission(id, toMissionModel(payload, id))
	if !ok {
		a.respondError(w, http.StatusNotFound, "mission not found")
		return
	}
	a.respondJSON(w, http.StatusOK, updated)
}

func (a *API) deleteMission(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		a.respondError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if !a.store.DeleteMission(id) {
		a.respondError(w, http.StatusNotFound, "mission not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func toMissionModel(payload missionPayload, id int) models.Mission {
	mission := models.Mission{
		ID:              id,
		Title:           payload.Title,
		Description:     payload.Description,
		Location:        payload.Location,
		Status:          payload.Status,
		AssignedPilotID: payload.AssignedPilotID,
		AssignedDroneID: payload.AssignedDroneID,
	}
	if payload.ScheduledDate != nil {
		mission.ScheduledDate = *payload.ScheduledDate
	}
	return mission
}
