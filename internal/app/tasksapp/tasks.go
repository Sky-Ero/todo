package tasksapp

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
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

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Info("starting tasks service", slog.String("mode", string(a.cfg.Mode)))

	switch a.cfg.Mode {
	case tasks.ModeApp:
		return a.runApp(ctx, log)
	case tasks.ModeDeadlineWatcher:
		return a.runDeadlineWatcher(ctx, log)
	default:
		return fmt.Errorf("unknown mode %q", a.cfg.Mode)
	}
}

// runApp serves the task/note HTTP API, authenticating requests against the
// auth service over gRPC.
func (a *App) runApp(ctx context.Context, log *slog.Logger) error {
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

	readyHandler := httpx.New(map[string]health.Pinger{
		"postgres":        db,
		"mongodb":         mongoClient,
		"redis":           redisClient,
		"nats":            js,
		"event_publisher": taskEventPublisher,
	})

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

	return a.serveHTTP(ctx, log, r)
}

func (a *App) runDeadlineWatcher(ctx context.Context, log *slog.Logger) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	db, err := postgres.New(&a.cfg.Postgres)
	if err != nil {
		return fmt.Errorf("failed to connect to Postgres: %w", err)
	}
	defer db.Close()

	js := nats.NewJetStream(a.cfg.Nats)
	defer js.Close()

	taskRepository := tasks.NewRepository(db.Pool())
	taskEventPublisher := tasks.NewEventPublisher(js.JetStream())

	readyHandler := httpx.New(map[string]health.Pinger{
		"postgres":        db,
		"nats":            js,
		"event_publisher": taskEventPublisher,
	})

	r := chi.NewRouter()
	r.Use(httpx.Logging(log))
	r.Get("/healthz", readyHandler.Healthz)
	r.Get("/readyz", readyHandler.Readyz)

	dw := tasks.NewDeadlineWatcher(taskRepository, taskEventPublisher, a.cfg.DeadlineWatchers, time.Now, log)
	go func() {
		if err := dw.Start(ctx); err != nil && !errors.Is(err, context.Canceled) {
			log.Error("deadline watcher failed", slog.Any("error", err))
			cancel()
		}
	}()

	return a.serveHTTP(ctx, log, r)
}

func (a *App) serveHTTP(ctx context.Context, log *slog.Logger, handler http.Handler) error {
	srv := &http.Server{
		Addr:         ":" + a.cfg.HTTP.Port,
		Handler:      handler,
		ReadTimeout:  a.cfg.HTTP.ReadTimeout,
		WriteTimeout: a.cfg.HTTP.WriteTimeout,
		IdleTimeout:  a.cfg.HTTP.IdleTimeout,
	}

	serverErr := make(chan error, 1)
	go func() {
		log.Info("starting HTTP server", slog.String("port", a.cfg.HTTP.Port))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- fmt.Errorf("listen and serve: %w", err)
		}
	}()

	select {
	case err := <-serverErr:
		return err
	case <-ctx.Done():
		log.Info("shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		if err := srv.Close(); err != nil {
			return fmt.Errorf("forced server close: %w", err)
		}
	}

	log.Info("server gracefully stopped")
	return nil
}
