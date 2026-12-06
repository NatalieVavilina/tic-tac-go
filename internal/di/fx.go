package di

import (
	"tic-tac/internal/app"
	"tic-tac/internal/datasource"
	"tic-tac/internal/web"

	"go.uber.org/fx"
)

func NewApp() *fx.App {
	return fx.New(
		fx.Provide(
			datasource.NewPostgres,

			fx.Annotate(
				datasource.NewRepository,
				fx.As(new(app.GameRepository)),
			),

			fx.Annotate(
				app.NewService,
				fx.As(new(web.GameService)),
			),

			web.NewHandler,

			fx.Annotate(
				datasource.NewUserRepository,
				fx.As(new(app.UserRepository)),
			),

			app.NewUserService,
			app.NewAuthService,
			web.NewAuthHandler,
			web.NewUserAuthenticator,
		),

		fx.Invoke(web.StartServer),
	)
}
