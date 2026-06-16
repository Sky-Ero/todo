package notifierapp

import (
	"context"
	"todo-service/internal/notifier"
	"todo-service/internal/platform/logger"
	"todo-service/internal/platform/nats"
)

type App struct {
	cfg *notifier.Config
}

func New(cfg *notifier.Config) *App {
	return &App{cfg: cfg}
}

func (app *App) Run(ctx context.Context) error {
	logger := logger.NewLogger(app.cfg.Log)

	logger.Info("Starting notifier app")

	js := nats.NewJetStream(app.cfg.NATS)

	defer js.Close()

	notifier := notifier.NewNotifier(logger, js)

	return notifier.Start(ctx)
}
