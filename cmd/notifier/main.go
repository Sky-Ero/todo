package main

import (
	"context"
	"os/signal"
	"syscall"
	"todo-service/internal/app/notifierapp"
	"todo-service/internal/notifier"
	"todo-service/internal/platform/config"
	"todo-service/internal/platform/logger"
)

func main() {
	cfg, err := config.Load[notifier.Config]("")

	if err != nil {
		panic(err)
	}

	app := notifierapp.New(&cfg)
	logger := logger.NewLogger(cfg.Log)

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	logger.Info("Starting notifier")

	go func() {
		if err := app.Run(ctx); err != nil {
			logger.Error("Failed to run notifier", "error", err)
		}
	}()

	<-ctx.Done()

	logger.Info("Notifier stopped")

}
