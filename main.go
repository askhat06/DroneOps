package main

import (
	"drone-ops/config"
	"drone-ops/handlers"
	"drone-ops/middleware"
	"drone-ops/store"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	store := store.NewStore()
	r := gin.Default()
	r.Use(middleware.CORSMiddleware())

	r.GET("/api/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})

	handlers.AuthRoutes(r, store)
	handlers.DroneRoutes(r, store)
	handlers.MissionRoutes(r, store)
	handlers.FlightLogRoutes(r, store)
	handlers.UserRoutes(r, store)

	r.Run(config.ServerPort)
}
