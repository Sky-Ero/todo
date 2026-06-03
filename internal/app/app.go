package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"todo-service/internal/platform/config"
	"todo-service/internal/platform/httpx"
	"todo-service/internal/platform/logger"
	"todo-service/internal/platform/repository/postgres"
	"todo-service/internal/platform/service"
)

type App struct {
	cfg *config.Config
}

func New(cfg *config.Config, log *slog.Logger) *App {

	return &App{
		cfg: cfg,
	}
}

func (a *App) Run() error {
	config := config.Load()
	log := logger.NewLogger(config.Log)

	db, err := postgres.New(&config.Postgres)
	if err != nil {
		return fmt.Errorf("failed to connect to Postgres: %w", err)
	}
	defer db.Close()

	checkers := map[string]service.Pinger{
		"postgres": db,
	}

	appHandler := handler.New(checkers)
	mux := http.NewServeMux()

	apiMux := http.NewServeMux()
	apiMux.HandleFunc("/healthz", appHandler.Healthz)
	apiMux.HandleFunc("/readyz", appHandler.Readyz)
	mux.Handle("/api/", http.StripPrefix("/api", apiMux))

	handler_ := handler.LoggingMiddleware(log)(mux)

	httpConf := config.HTTP

	srv := &http.Server{
		Addr:         ":" + httpConf.Port,
		Handler:      handler_,
		ReadTimeout:  httpConf.ReadTimeout,
		WriteTimeout: httpConf.WriteTimeout,
		IdleTimeout:  httpConf.IdleTimeout,
	}

	serverErrors := make(chan error, 1)

	go func() {
		log.Info("starting HTTP server", slog.String("port", httpConf.Port))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- fmt.Errorf("listen and serve: %w", err)
		}
	}()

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
