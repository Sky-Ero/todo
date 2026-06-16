package main

import (
	"context"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"todo-service/internal/app/tasksapp"
	"todo-service/internal/platform/config"
	"todo-service/internal/tasks"
)

func main() {
	cfg, err := config.Load[tasks.Config]("")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	log := slog.New(slog.NewTextHandler(os.Stdout, nil))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// A second signal during graceful shutdown forces an immediate exit.
	go func() {
		<-ctx.Done()
		stop()
	}()

	if err := tasksapp.New(&cfg).Run(ctx); err != nil {
		log.Error("application error", slog.Any("error", err))
		os.Exit(1)
	}
}
