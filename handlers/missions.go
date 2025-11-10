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

func MissionRoutes(r *gin.Engine, s *store.Store) {
	group := r.Group("/api/missions")
	group.GET("", func(c *gin.Context) {
		c.JSON(http.StatusOK, s.ListMissions())
	})

	auth := r.Group("/api/missions", middleware.AuthRequired())

	auth.POST("", middleware.RequireRole(models.RoleAdmin, models.RoleDispatcher), func(c *gin.Context) {
		var m models.Mission
		if err := c.BindJSON(&m); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "bad json"})
			return
		}
		c.JSON(http.StatusCreated, s.CreateMission(m))
	})

	auth.PUT("/:id", middleware.RequireRole(models.RoleAdmin, models.RoleDispatcher), func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}
		var m models.Mission
		if err := c.BindJSON(&m); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "bad json"})
			return
		}
		updated, ok := s.UpdateMission(id, m)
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
		if !s.DeleteMission(id) {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		c.Status(http.StatusNoContent)
	})
}
