package handlers

import (
	"errors"

	"drone-ops/middleware"
	"drone-ops/models"
	"drone-ops/store"
)

type createUserRequest struct {
	Email    string      `json:"email" validate:"required,email"`
	Password string      `json:"password" validate:"required,min=12"`
	FullName string      `json:"full_name" validate:"required"`
	Role     models.Role `json:"role" validate:"required,oneof=admin dispatcher pilot"`
}

// RegisterUserRoutes wires admin-only user management endpoints.
func (a *API) RegisterUserRoutes(r *mux.Router) {
	admin := r.PathPrefix("/api/users").Subrouter()
	admin.Use(middleware.AuthRequired())
	admin.Use(middleware.RequireRole(models.RoleAdmin))

	admin.HandleFunc("", a.listUsers).Methods(http.MethodGet).Name("list_users")
	admin.HandleFunc("", a.createUser).Methods(http.MethodPost).Name("create_user")
	admin.HandleFunc("/{email}", a.deleteUser).Methods(http.MethodDelete).Name("delete_user")
}

func (a *API) listUsers(w http.ResponseWriter, r *http.Request) {
	a.respondJSON(w, http.StatusOK, a.store.ListUsers())
}

func (a *API) createUser(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		a.respondError(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	if err := a.validate.Struct(req); err != nil {
		a.respondError(w, http.StatusBadRequest, validationMessage(err))
		return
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
		a.logger.Error("failed to create user", slog.Any("error", err))
		a.respondError(w, http.StatusInternalServerError, "could not create user")
		return
	}
	a.respondJSON(w, http.StatusCreated, user)
}

func (a *API) deleteUser(w http.ResponseWriter, r *http.Request) {
	email := mux.Vars(r)["email"]
	if email == "" {
		a.respondError(w, http.StatusBadRequest, "email is required")
		return
	}
	if !a.store.DeleteUser(email) {
		a.respondError(w, http.StatusNotFound, "user not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
