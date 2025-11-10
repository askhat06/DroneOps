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

func DroneRoutes(r *gin.Engine, s *store.Store) {
	group := r.Group("/api/drones")
	group.GET("", func(c *gin.Context) {
		c.JSON(http.StatusOK, s.ListDrones())
	})

	auth := r.Group("/api/drones", middleware.AuthRequired())

	auth.POST("", middleware.RequireRole(models.RoleAdmin), func(c *gin.Context) {
		var d models.Drone
		if err := c.BindJSON(&d); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "bad json"})
			return
		}
		c.JSON(http.StatusCreated, s.CreateDrone(d))
	})

	auth.PUT("/:id", middleware.RequireRole(models.RoleAdmin), func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}
		var d models.Drone
		if err := c.BindJSON(&d); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "bad json"})
			return
		}
		updated, ok := s.UpdateDrone(id, d)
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
		if !s.DeleteDrone(id) {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		c.Status(http.StatusNoContent)
	})
}
