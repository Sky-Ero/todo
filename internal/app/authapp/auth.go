package authapp

import (
	"context"
	"fmt"
	"net"

	"todo-service/internal/auth"
	"todo-service/internal/platform/grpcx"
	"todo-service/internal/platform/health"
	"todo-service/internal/platform/httpx"
	"todo-service/internal/platform/jwt"
	"todo-service/internal/platform/logger"
	"todo-service/internal/platform/metrics"
	"todo-service/internal/platform/redis"
	"todo-service/internal/platform/repository/postgres"
	"todo-service/internal/platform/run"

	"github.com/go-chi/chi/v5"
	"google.golang.org/grpc"
)

type App struct {
	cfg *auth.Config
}

func New(cfg *auth.Config) *App {
	return &App{cfg: cfg}
}

func (a *App) Run(ctx context.Context) error {
	log := logger.NewLogger(a.cfg.Log)

	if a.cfg.JWT.Secret == "" {
		return fmt.Errorf("JWT secret must be set")
	}

	db, err := postgres.New(&a.cfg.Postgres)
	if err != nil {
		return fmt.Errorf("failed to connect to Postgres: %w", err)
	}
	defer db.Close()
	metrics.RegisterDBPool("auth", db.Pool())

	redisClient := redis.NewRedisClient(&a.cfg.Redis)
	defer redisClient.Close()

	repo := auth.NewRepository(db.Pool())
	hasher := auth.NewBcryptHasher(10) // TODO move cost to config
	tokenSigner := jwt.NewHS256Signer(a.cfg.JWT.Secret, a.cfg.JWT.Expiration)
	authService := auth.NewService(repo, repo, hasher, tokenSigner, tokenSigner)
	cachedProfileRepo := auth.NewCachedProfileRepository(repo, redisClient.RDB(), a.cfg.Cache.TTL)
	profileService := auth.NewProfileService(cachedProfileRepo)

	readyHandler := httpx.New(map[string]health.Pinger{
		"postgres": db,
		"redis":    redisClient,
	})
	authHandler := auth.NewHandler(authService, profileService)

	r := chi.NewRouter()
	r.Use(metrics.HTTPMiddleware("auth"))
	r.Use(httpx.Logging(log))
	r.Get("/healthz", readyHandler.Healthz)
	r.Get("/readyz", readyHandler.Readyz)
	r.Handle("/metrics", metrics.Handler())
	r.Post("/auth/register", authHandler.Register)
	r.Post("/auth/login", authHandler.Login)
	r.Post("/auth/refresh", authHandler.Refresh)
	r.Group(func(r chi.Router) {
		r.Use(auth.Verify(tokenSigner))
		r.Get("/auth/me", authHandler.Me)
		r.Post("/auth/logout", authHandler.Logout)

		r.Group(func(r chi.Router) {
			r.Use(auth.RequireAdmin(profileService))
			r.Get("/auth/users/{id}", authHandler.GetUser)
		})
	})

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", a.cfg.GRPC.Port))
	if err != nil {
		return fmt.Errorf("failed to listen on gRPC port: %w", err)
	}
	gRPCServer := grpc.NewServer(grpc.ChainUnaryInterceptor(
		grpcx.ServerLoggingInterceptor(log),
		metrics.GRPCUnaryInterceptor("auth"),
	))
	auth.RegisterGRPCServer(gRPCServer, authService)

	var g run.Group
	g.Add("http", func(ctx context.Context) error {
		return httpx.Serve(ctx, log, a.cfg.HTTP, r)
	})
	g.Add("grpc", func(ctx context.Context) error {
		return grpcx.Serve(ctx, log, gRPCServer, lis)
	})

	log.Info("starting auth service")
	return g.Run(ctx)
}
