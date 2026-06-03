package main

import (
	"log/slog"
	"os"
	"todo-service/internal/app"
	"todo-service/internal/platform/config"
)

func main() {
	cfg := config.Load()
	log := slog.New(slog.NewTextHandler(os.Stdout, nil))

	app := app.New(cfg, log)
	if err := app.Run(); err != nil {
		log.Error("application error", slog.Any("error", err))
		os.Exit(1)
	}
}
