package telegramapp

import (
	"context"
	"fmt"

	authv1 "todo-service/gen/go/auth/v1"
	"todo-service/internal/auth"
	"todo-service/internal/platform/grpcx"
	"todo-service/internal/platform/health"
	"todo-service/internal/platform/httpx"
	"todo-service/internal/platform/logger"
	"todo-service/internal/platform/metrics"
	"todo-service/internal/platform/nats"
	"todo-service/internal/platform/redis"
	"todo-service/internal/platform/repository/postgres"
	"todo-service/internal/platform/run"
	"todo-service/internal/telegram"

	"github.com/go-chi/chi/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type App struct {
	cfg *telegram.Config
}

func New(cfg *telegram.Config) *App {
	return &App{cfg: cfg}
}

func (a *App) Run(ctx context.Context) error {
	log := logger.NewLogger(a.cfg.Log)

	if a.cfg.Bot.Token == "" {
		return fmt.Errorf("TELEGRAM_BOT_TOKEN must be set")
	}

	db, err := postgres.New(&a.cfg.Postgres)
	if err != nil {
		return fmt.Errorf("failed to connect to Postgres: %w", err)
	}
	defer db.Close()
	metrics.RegisterDBPool("telegram", db.Pool())

	redisClient := redis.NewRedisClient(&a.cfg.Redis)
	defer redisClient.Close()

	js := nats.NewJetStream(a.cfg.Nats)
	defer js.Close()

	authConn, err := grpc.NewClient(a.cfg.Auth.Endpoint,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithChainUnaryInterceptor(grpcx.ClientLoggingInterceptor(log)),
	)
	if err != nil {
		return fmt.Errorf("failed to connect to auth service: %w", err)
	}
	defer authConn.Close()
	authClient := authv1.NewAuthClient(authConn)

	links := telegram.NewRepository(db.Pool())
	tokens := telegram.NewTokenStore(redisClient.RDB(), a.cfg.LinkTokenTTL)

	tgBot, err := telegram.NewBot(a.cfg.Bot.Token, tokens, links, log)
	if err != nil {
		return fmt.Errorf("failed to init telegram bot: %w", err)
	}

	consumer := telegram.NewConsumer(js, links, tgBot, log)
	linkHandler := telegram.NewLinkHandler(tokens, a.cfg.Bot.Username)

	readyHandler := httpx.New(map[string]health.Pinger{
		"postgres": db,
		"redis":    redisClient,
		"nats":     js,
	})

	r := chi.NewRouter()
	r.Use(metrics.HTTPMiddleware("telegram"))
	r.Use(httpx.Logging(log))
	r.Get("/healthz", readyHandler.Healthz)
	r.Get("/readyz", readyHandler.Readyz)
	r.Handle("/metrics", metrics.Handler())
	r.Group(func(r chi.Router) {
		r.Use(auth.Verify(auth.NewGRPCTokenVerifier(authClient)))
		r.Post("/telegram/link", linkHandler.CreateLink)
	})

	var g run.Group
	g.Add("http", func(ctx context.Context) error {
		return httpx.Serve(ctx, log, a.cfg.HTTP, r)
	})
	g.Add("bot", tgBot.Run)
	g.Add("consumer", consumer.Start)

	log.Info("starting telegram service")
	return g.Run(ctx)
}
