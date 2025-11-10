package handlers

import (
	"errors"

	"drone-ops/middleware"
	"drone-ops/models"
	"drone-ops/store"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Only Admin can manage users
func UserRoutes(r *gin.Engine, s *store.Store) {
	group := r.Group("/api/users", middleware.AuthRequired(), middleware.RequireRole(models.RoleAdmin))

	// List all users
	group.GET("", func(c *gin.Context) {
		c.JSON(http.StatusOK, s.ListUsers())
	})

	// Create new user
	type CreateUserReq struct {
		Email    string      `json:"email"`
		Password string      `json:"password"`
		FullName string      `json:"full_name"`
		Role     models.Role `json:"role"`
	}

	group.POST("", func(c *gin.Context) {
		var req CreateUserReq
		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json"})
			return
		}
		if req.Email == "" || req.Password == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "missing email or password"})
			return
		}
		user, err := s.CreateUser(req.Email, req.Password, req.Role, req.FullName)
		if err != nil {
			if errors.Is(err, store.ErrUserExists) {
				c.JSON(http.StatusConflict, gin.H{"error": "user already exists"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create user"})
			return
		}
		c.JSON(http.StatusCreated, user)
	})

	// Delete user by email
	group.DELETE("/:email", func(c *gin.Context) {
		email := c.Param("email")
		if !s.DeleteUser(email) {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		c.Status(http.StatusNoContent)
	})
}
