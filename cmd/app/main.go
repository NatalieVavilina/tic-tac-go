package main

import "tic-tac/internal/di"

func main() {
	app := di.NewApp()
	app.Run()
}
