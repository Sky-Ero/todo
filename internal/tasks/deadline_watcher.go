package tasks

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"todo-service/internal/platform/metrics"

	"github.com/google/uuid"
)

//go:generate go tool mockgen -source=deadline_watcher.go -destination=mock_deadline_watcher_test.go -package=tasks

type DeadlineWatcherRepo interface {
	GetActiveTasksWithinDeadline(ctx context.Context, now time.Time, within time.Duration) ([]Task, error)
	UpdateDeadlineNotified(ctx context.Context, taskIDs ...int64) error
}

type DeadlineWatcherConfig struct {
	DeadlineWithin time.Duration `env:"DEADLINE_WITHIN" envDefault:"24h"`
	CheckInterval  time.Duration `env:"CHECK_INTERVAL" envDefault:"1m"`
}

type DeadlineWatcher struct {
	repo     DeadlineWatcherRepo
	eventPub EventPublisher
	cfg      DeadlineWatcherConfig
	clock    func() time.Time
	logger   *slog.Logger
}

func NewDeadlineWatcher(repo DeadlineWatcherRepo,
	eventPub EventPublisher,
	cfg DeadlineWatcherConfig,
	clock func() time.Time,
	logger *slog.Logger) *DeadlineWatcher {

	return &DeadlineWatcher{
		repo:     repo,
		eventPub: eventPub,
		cfg:      cfg,
		clock:    clock,
		logger:   logger,
	}
}

func (w *DeadlineWatcher) Start(ctx context.Context) error {
	ticker := time.NewTicker(w.cfg.CheckInterval)
	defer ticker.Stop()
	err := w.checkDeadlines(ctx)
	if err != nil {
		return err
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := w.checkDeadlines(ctx); err != nil {
				w.logger.Error("Error checking deadlines", "error", err)
			}
		}
	}
}

func (w *DeadlineWatcher) checkDeadlines(ctx context.Context) error {
	start := time.Now()
	defer func() { metrics.WatcherTick(time.Since(start)) }()

	dueTasks, err := w.repo.GetActiveTasksWithinDeadline(ctx, w.clock(), w.cfg.DeadlineWithin)
	if err != nil {
		return err
	}
	metrics.WatcherTasksProcessed(len(dueTasks))

	// Mark only the tasks whose event actually went out: a single publish
	// failure must not block the rest of the batch, nor mark a task notified
	// when its event was never sent. Unmarked tasks are retried next tick, and
	// the stable event ID lets JetStream dedup that replay.
	notified := make([]int64, 0, len(dueTasks))
	for _, task := range dueTasks {
		event := TaskEvent{
			ID:        deadlineEventID(task.ID),
			EventType: EventTaskDeadlineApproaching,
			TaskID:    task.ID,
			UserID:    task.UserID,
			Timestamp: w.clock(),
			Payload: TaskEventPayload{
				Title:       task.Title,
				Status:      task.Status.String(),
				Description: task.Description,
				Deadline:    task.Deadline,
			},
		}
		err := w.eventPub.Publish(ctx, event)
		metrics.WatcherEventPublished(err)
		if err != nil {
			w.logger.Error("failed to publish deadline event", "task_id", task.ID, "error", err)
			continue
		}
		notified = append(notified, task.ID)
	}

	if len(notified) == 0 {
		return nil
	}

	if err := w.repo.UpdateDeadlineNotified(ctx, notified...); err != nil {
		return err
	}

	w.logger.Info("marked tasks as deadline-notified", "task_ids", notified)

	return nil
}

// deadlineEventID derives a stable event ID for a task's deadline notification
// so that a replayed publish (e.g. a crash between publishing and marking the
// task notified) carries the same Nats-Msg-Id and is deduplicated by JetStream.
func deadlineEventID(taskID int64) uuid.UUID {
	return uuid.NewSHA1(uuid.NameSpaceOID, []byte(fmt.Sprintf("deadline:%d", taskID)))
}
