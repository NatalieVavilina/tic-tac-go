package web

import (
	"context"
	"log"
	"net/http"

	"go.uber.org/fx"
)

func StartServer(
	lc fx.Lifecycle,
	handler *Handler,
	authHandler *AuthHandler,
	authenticator *UserAuthenticator,
) {
	mux := http.NewServeMux()

	// Регистрация и авторизация
	mux.HandleFunc("/signup", authHandler.SignUp)
	mux.HandleFunc("/authorize", authHandler.Authorize)

	// Игровые запросы с защитой авторизацией
	mux.HandleFunc("POST /game", authenticator.Protect(handler.CreateGame))
	mux.HandleFunc("GET /game", authenticator.Protect(handler.ListAvailableGames))
	mux.HandleFunc("POST /game/{uuid}/join", authenticator.Protect(handler.JoinGame))
	mux.HandleFunc("GET /game/{uuid}", authenticator.Protect(handler.GetGame))
	mux.HandleFunc("POST /game/{uuid}", authenticator.Protect(handler.PostGame))
	mux.HandleFunc("GET /user/{uuid}", authenticator.Protect(authHandler.GetUser))

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			log.Println("server started on http://localhost:8080")

			go func() {
				err := server.ListenAndServe()
				if err != nil && err != http.ErrServerClosed {
					log.Println(err)
				}
			}()

			return nil
		},
		OnStop: func(ctx context.Context) error {
			log.Println("server stopped")
			return server.Shutdown(ctx)
		},
	})
}
