package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/gorilla/mux"

	"drone-ops/middleware"
)

type loginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

type loginResponse struct {
	Token string `json:"token"`
	Role  string `json:"role"`
	Name  string `json:"name"`
}

// RegisterAuthRoutes configures authentication endpoints.
func (a *API) RegisterAuthRoutes(r *mux.Router) {
	r.HandleFunc("/api/login", func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		var payload loginRequest
		if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
			a.respondError(w, http.StatusBadRequest, "invalid request payload")
			return
		}
		if err := a.validate.Struct(payload); err != nil {
			a.respondError(w, http.StatusBadRequest, validationMessage(err))
			return
		}

		user, ok := a.store.GetUser(payload.Email)
		if !ok {
			a.respondError(w, http.StatusUnauthorized, "invalid credentials")
			return
		}
		if err := user.ComparePassword(payload.Password); err != nil {
			a.respondError(w, http.StatusUnauthorized, "invalid credentials")
			return
		}

		token, err := middleware.NewToken(user.Email, user.Role)
		if err != nil {
			a.logger.Error("failed to sign jwt", slog.Any("error", err))
			a.respondError(w, http.StatusInternalServerError, "unable to sign token")
			return
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenStr, err := token.SignedString(config.JWTSecret)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create token"})
			return
		}

		c.JSON(http.StatusOK, LoginRes{
			Token: tokenStr,
			Role:  user.Role,
			Name:  user.FullName,
		})
	})
}
