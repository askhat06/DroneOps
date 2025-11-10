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

func FlightLogRoutes(r *gin.Engine, s *store.Store) {
	group := r.Group("/api/flightlogs")

	group.GET("", func(c *gin.Context) {
		filter := map[string]string{
			"pilot_id":   c.Query("pilot_id"),
			"mission_id": c.Query("mission_id"),
			"from":       c.Query("from"),
			"to":         c.Query("to"),
		}
		c.JSON(http.StatusOK, s.ListFlightLogs(filter))
	})

	auth := r.Group("/api/flightlogs", middleware.AuthRequired())

	auth.POST("", middleware.RequireRole(models.RolePilot), func(c *gin.Context) {
		var f models.FlightLog
		if err := c.BindJSON(&f); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "bad json"})
			return
		}

		if f.MissionID == 0 || f.DroneID == 0 || f.PilotID == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "mission_id, pilot_id, drone_id required"})
			return
		}

		c.JSON(http.StatusCreated, s.CreateFlightLog(f))
	})

	auth.PUT("/:id", middleware.RequireRole(models.RolePilot), func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}
		var f models.FlightLog
		if err := c.BindJSON(&f); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "bad json"})
			return
		}
		updated, ok := s.UpdateFlightLog(id, f)
		if !ok {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		c.JSON(http.StatusOK, updated)
	})

	auth.DELETE("/:id", middleware.RequireRole(models.RoleAdmin), func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}
		if !s.DeleteFlightLog(id) {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		c.Status(http.StatusNoContent)
	})
}
