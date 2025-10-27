package main

import (
	"go-cli-scaffold/internal/app"
)

func main() {
	application := app.NewApp()

	if err := application.Run(); err != nil {
		application.Fatal("Application failed", "error", err)
	}
}