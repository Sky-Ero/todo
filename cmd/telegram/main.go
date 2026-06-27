package main

import (
	"context"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"todo-service/internal/app/telegramapp"
	"todo-service/internal/platform/config"
	"todo-service/internal/telegram"
)

func main() {
	cfg, err := config.Load[telegram.Config]("")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// A second signal during graceful shutdown forces an immediate exit.
	go func() {
		<-ctx.Done()
		stop()
	}()

	if err := telegramapp.New(&cfg).Run(ctx); err != nil {
		logger.Error("application error", slog.Any("error", err))
		os.Exit(1)
	}
}
