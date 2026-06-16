package main

import (
	"context"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"todo-service/internal/app/authapp"
	"todo-service/internal/auth"
	"todo-service/internal/platform/config"
)

func main() {
	cfg, err := config.Load[auth.Config]("")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	log := slog.New(slog.NewTextHandler(os.Stdout, nil))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := authapp.New(&cfg).Run(ctx); err != nil {
		log.Error("application error", slog.Any("error", err))
		os.Exit(1)
	}
}
