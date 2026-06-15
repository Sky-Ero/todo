package main

import (
	"log"
	"log/slog"
	"os"
	app "todo-service/internal/app/tasks"
	"todo-service/internal/platform/config"
	"todo-service/internal/tasks"
)

func main() {
	cfg, err := config.Load[tasks.Config]("")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	log := slog.New(slog.NewTextHandler(os.Stdout, nil))

	app := app.New(cfg, log)
	if err := app.Run(); err != nil {
		log.Error("application error", slog.Any("error", err))
		os.Exit(1)
	}
}
