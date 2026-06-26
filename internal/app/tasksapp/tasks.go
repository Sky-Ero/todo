package tasksapp

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	authv1 "todo-service/gen/go/auth/v1"
	"todo-service/internal/auth"
	"todo-service/internal/platform/grpcx"
	"todo-service/internal/platform/health"
	"todo-service/internal/platform/httpx"
	"todo-service/internal/platform/logger"
	"todo-service/internal/platform/metrics"
	"todo-service/internal/platform/nats"
	"todo-service/internal/platform/redis"
	"todo-service/internal/platform/repository/mongo"
	"todo-service/internal/platform/repository/postgres"
	"todo-service/internal/platform/run"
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

func (a *App) Run(ctx context.Context) error {
	log := logger.NewLogger(a.cfg.Log)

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
	metrics.RegisterDBPool("tasks", db.Pool())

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
	r.Use(metrics.HTTPMiddleware("tasks"))
	r.Use(httpx.Logging(log))
	r.Get("/healthz", readyHandler.Healthz)
	r.Get("/readyz", readyHandler.Readyz)
	r.Handle("/metrics", metrics.Handler())
	r.Group(func(r chi.Router) {
		r.Use(auth.Verify(auth.NewGRPCTokenVerifier(authClient)))

		r.Get("/tasks", taskHandler.ListTasks)
		r.Get("/tasks/{id}", taskHandler.GetTaskByID)
		r.Post("/tasks", taskHandler.CreateTask)
		r.Patch("/tasks/{id}", taskHandler.UpdateTask)
		r.Delete("/tasks/{id}", taskHandler.DeleteTask)

		r.Post("/tasks/{id}/notes", taskHandler.AddNote)
		r.Get("/tasks/{id}/notes", taskHandler.GetNotes)
		r.Delete("/notes/{noteId}", taskHandler.DeleteNote)
	})

	var g run.Group
	g.Add("http", func(ctx context.Context) error {
		return httpx.Serve(ctx, log, a.cfg.HTTP, r)
	})
	return g.Run(ctx)
}

// runDeadlineWatcher periodically scans for tasks with an approaching deadline
// and publishes events. It only needs Postgres and NATS, plus a health server.
func (a *App) runDeadlineWatcher(ctx context.Context, log *slog.Logger) error {
	db, err := postgres.New(&a.cfg.Postgres)
	if err != nil {
		return fmt.Errorf("failed to connect to Postgres: %w", err)
	}
	defer db.Close()
	metrics.RegisterDBPool("tasks-watcher", db.Pool())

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
	r.Use(metrics.HTTPMiddleware("tasks-watcher"))
	r.Use(httpx.Logging(log))
	r.Get("/healthz", readyHandler.Healthz)
	r.Get("/readyz", readyHandler.Readyz)
	r.Handle("/metrics", metrics.Handler())

	dw := tasks.NewDeadlineWatcher(taskRepository, taskEventPublisher, a.cfg.DeadlineWatchers, time.Now, log)

	var g run.Group
	g.Add("http", func(ctx context.Context) error {
		return httpx.Serve(ctx, log, a.cfg.HTTP, r)
	})
	g.Add("deadline-watcher", func(ctx context.Context) error {
		return dw.Start(ctx)
	})
	return g.Run(ctx)
}
