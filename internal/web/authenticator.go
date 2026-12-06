package web

import (
	"context"
	"net/http"

	"tic-tac/internal/app"
)

type contextKey string

const userUUIDKey contextKey = "userUUID"

type UserAuthenticator struct {
	authService *app.AuthService
}

func NewUserAuthenticator(authService *app.AuthService) *UserAuthenticator {
	return &UserAuthenticator{
		authService: authService,
	}
}

func (a *UserAuthenticator) Protect(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")

		uuid, err := a.authService.Authorize(header)

		if err != nil {
			w.Header().Set("WWW-Authenticate", `Basic realm="tic-tac"`)
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}

		ctx := context.WithValue(r.Context(), userUUIDKey, uuid)

		next(w, r.WithContext(ctx))
	}
}
