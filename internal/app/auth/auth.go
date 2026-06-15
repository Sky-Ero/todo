package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"todo-service/internal/auth"
	"todo-service/internal/platform/grpcx"
	"todo-service/internal/platform/httpx"
	"todo-service/internal/platform/jwt"
	"todo-service/internal/platform/logger"
	"todo-service/internal/platform/repository/postgres"
	"todo-service/internal/platform/service"

	"github.com/go-chi/chi/v5"
	"google.golang.org/grpc"
)

type App struct {
	cfg *auth.Config
}

func New(cfg *auth.Config) *App {
	return &App{
		cfg: cfg,
	}
}

func (a *App) Run() error {
	log := logger.NewLogger(a.cfg.Log)

	if a.cfg.JWT.Secret == "" {
		return fmt.Errorf("JWT secret must be set")
	}

	db, err := postgres.New(&a.cfg.Postgres)
	if err != nil {
		return fmt.Errorf("failed to connect to Postgres: %w", err)
	}
	defer db.Close()

	userRepository := auth.NewCredRepository(db.Pool())
	tokenRepository := auth.NewTokenRepository(db.Pool())

	hasher := auth.NewBcryptHasher(10) // TODO move cost to config
	tokenSigner := jwt.NewHS256Signer(a.cfg.JWT.Secret, a.cfg.JWT.Expiration)

	authService := auth.NewService(
		userRepository,
		tokenRepository,
		hasher,
		tokenSigner,
		tokenSigner,
	)

	checkers := map[string]service.Pinger{
		"postgres": db,
	}

	readyHandler := httpx.New(checkers)
	authHandler := auth.NewHandler(authService)

	r := chi.NewRouter()

	r.Use(httpx.Logging(log))

	r.Get("/healthz", readyHandler.Healthz)
	r.Get("/readyz", readyHandler.Readyz)

	r.Post("/auth/register", authHandler.Register)
	r.Post("/auth/login", authHandler.Login)
	r.Post("/auth/refresh", authHandler.Refresh)

	r.Group(func(r chi.Router) {
		r.Use(auth.Verify(tokenSigner))
		r.Post("/logout", authHandler.Logout)
	})

	srv := &http.Server{
		Addr:         ":" + a.cfg.HTTP.Port,
		Handler:      r,
		ReadTimeout:  a.cfg.HTTP.ReadTimeout,
		WriteTimeout: a.cfg.HTTP.WriteTimeout,
		IdleTimeout:  a.cfg.HTTP.IdleTimeout,
	}

	serverErrors := make(chan error, 1)

	go func() {
		log.Info("starting HTTP server", slog.String("port", a.cfg.HTTP.Port))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- fmt.Errorf("listen and serve: %w", err)
		}
	}()

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", a.cfg.GRPC.Port))
	if err != nil {
		return fmt.Errorf("failed to listen on gRPC port: %w", err)
	}

	gRPCServer := grpc.NewServer(
		grpcx.ServerOptionWithLogger(log),
	)
	auth.RegisterGRPCServer(gRPCServer, authService)

	go func() {
		log.Info("starting gRPC server", slog.Int("port", a.cfg.GRPC.Port))
		if err := gRPCServer.Serve(lis); err != nil {
			log.Error("failed to serve gRPC", slog.Int("port", a.cfg.GRPC.Port), slog.Any("error", err))
			serverErrors <- fmt.Errorf("failed to serve gRPC: %w", err)
		}
	}()

	log.Info("servers started")

	shutdownSignal := make(chan os.Signal, 1)
	signal.Notify(shutdownSignal, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		return fmt.Errorf("server error: %w", err)

	case sig := <-shutdownSignal:
		log.Info("shutdown signal received", slog.String("signal", sig.String()))

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := srv.Shutdown(ctx); err != nil {
			if err := srv.Close(); err != nil {
				return fmt.Errorf("forced server close: %w", err)
			}
		}

		log.Info("server gracefully stopped")
	}

	return nil
}
