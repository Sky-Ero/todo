package tasksapp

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

	authv1 "todo-service/gen/go/auth/v1"
	"todo-service/internal/auth"
	"todo-service/internal/platform/grpcx"
	"todo-service/internal/platform/health"
	"todo-service/internal/platform/httpx"
	"todo-service/internal/platform/logger"
	"todo-service/internal/platform/nats"
	"todo-service/internal/platform/redis"
	"todo-service/internal/platform/repository/mongo"
	"todo-service/internal/platform/repository/postgres"
	"todo-service/internal/tasks"

	"github.com/go-chi/chi/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type App struct {
	cfg *tasks.Config
}

func New(cfg *tasks.Config) *App {
	return &App{cfg: cfg}
}

func (a *App) Run() error {
	log := logger.NewLogger(a.cfg.Log)

	db, err := postgres.New(&a.cfg.Postgres)
	if err != nil {
		return fmt.Errorf("failed to connect to Postgres: %w", err)
	}
	defer db.Close()

	mongoClient, err := mongo.NewMongoClient(a.cfg.Mongo)
	if err != nil {
		return fmt.Errorf("failed to connect to MongoDB: %w", err)
	}
	defer func() {
		mongoCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		mongoClient.Close(mongoCtx)
	}()

	redisClient := redis.NewRedisClient(&a.cfg.Redis)
	defer redisClient.Close()

	js := nats.NewJetStream(a.cfg.Nats)
	defer js.Close()

	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithChainUnaryInterceptor(grpcx.ClientLoggingInterceptor(log)),
	}

	authConn, err := grpc.NewClient(a.cfg.Auth.Endpoint, opts...)
	if err != nil {
		return fmt.Errorf("failed to connect to auth service: %w", err)
	}

	defer authConn.Close()

	authClient := authv1.NewAuthClient(authConn)

	taskRepository := tasks.NewRepository(db.Pool())
	cachedTaskRepository := tasks.NewCachedRepository(taskRepository, redisClient.RDB(), a.cfg.Cache.TTL)
	taskService := tasks.NewService(cachedTaskRepository, time.Now)

	noteRepository := tasks.NewNoteRepository(mongoClient.Database(a.cfg.Mongo.NotesDB))
	noteService := tasks.NewNoteService(noteRepository, time.Now)

	taskEventPublisher := tasks.NewEventPublisher(js.JetStream())

	taskUseCase := tasks.NewUseCase(taskService, noteService, taskEventPublisher, time.Now)
	taskHandler := tasks.NewHandler(taskUseCase)

	checkers := map[string]health.Pinger{
		"postgres":        db,
		"mongodb":         mongoClient,
		"redis":           redisClient,
		"nats":            js,
		"event_publisher": taskEventPublisher,
	}
	readyHandler := httpx.New(checkers)

	r := chi.NewRouter()

	r.Use(httpx.Logging(log))

	r.Get("/healthz", readyHandler.Healthz)
	r.Get("/readyz", readyHandler.Readyz)

	r.Group(func(r chi.Router) {
		r.Use(auth.Verify(auth.NewGRPCTokenVerifier(authClient)))

		r.Get("/tasks", taskHandler.ListTasks)
		r.Get("/tasks/{id}", taskHandler.GetTaskByID)
		r.Post("/tasks", taskHandler.CreateTask)
		r.Patch("/tasks/{id}", taskHandler.UpdateTask)
		r.Delete("/tasks/{id}", taskHandler.DeleteTask)

		r.Post("/tasks/{id}/notes", taskHandler.AddNote)
		r.Get("/tasks/{id}/notes", taskHandler.GetNotes)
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
