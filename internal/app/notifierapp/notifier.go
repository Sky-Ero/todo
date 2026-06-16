package notifierapp

import (
	"context"

	"todo-service/internal/notifier"
	"todo-service/internal/platform/health"
	"todo-service/internal/platform/httpx"
	"todo-service/internal/platform/logger"
	"todo-service/internal/platform/nats"
	"todo-service/internal/platform/run"

	"github.com/go-chi/chi/v5"
)

type App struct {
	cfg *notifier.Config
}

func New(cfg *notifier.Config) *App {
	return &App{cfg: cfg}
}

func (app *App) Run(ctx context.Context) error {
	log := logger.NewLogger(app.cfg.Log)
	log.Info("starting notifier")

	js := nats.NewJetStream(app.cfg.NATS)
	defer js.Close()

	ntf := notifier.NewNotifier(log, js)

	readyHandler := httpx.New(map[string]health.Pinger{
		"nats": js,
	})

	r := chi.NewRouter()
	r.Use(httpx.Logging(log))
	r.Get("/healthz", readyHandler.Healthz)
	r.Get("/readyz", readyHandler.Readyz)

	var g run.Group
	g.Add("http", func(ctx context.Context) error {
		return httpx.Serve(ctx, log, app.cfg.HTTP, r)
	})
	g.Add("subscription", func(ctx context.Context) error {
		return ntf.Start(ctx)
	})
	return g.Run(ctx)
}
