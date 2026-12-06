package web

import (
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"net/http"

	"tic-tac/internal/api"
	"tic-tac/internal/app"
)

type AuthHandler struct {
	authService *app.AuthService
	userService *app.UserService
}

func NewAuthHandler(authService *app.AuthService, userService *app.UserService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		userService: userService,
	}
}

func (h *AuthHandler) SignUp(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var request api.SignUpRequest

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	success := h.authService.SignUp(request)

	if !success {
		writeError(w, http.StatusBadRequest, "registration failed")
		return
	}

	writeJSON(w, http.StatusCreated, api.SignUpResponse{
		Success: true,
	})
}

func (h *AuthHandler) Authorize(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	header := r.Header.Get("Authorization")

	uuid, err := h.authService.Authorize(header)
	if err != nil {
		w.Header().Set("WWW-Authenticate", `Basic realm="tic-tac"`)
		writeError(w, http.StatusUnauthorized, "invalid login or password")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"uuid": uuid,
	})
}

func (h *AuthHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	user, err := h.userService.GetByUUID(r.PathValue("uuid"))
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		writeError(w, http.StatusNotFound, "user not found")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not load user")
	default:
		writeJSON(w, http.StatusOK, api.UserResponse{
			UUID:  user.UUID,
			Login: user.Login,
		})
	}
}
