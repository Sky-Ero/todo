package tasks

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
)

func TestDeadlineWatcher_marksOnlyPublishedTasks(t *testing.T) {
	ctrl := gomock.NewController(t)

	due := []Task{
		{ID: 1, UserID: uuid.New(), Status: StatusTodo},
		{ID: 2, UserID: uuid.New(), Status: StatusTodo},
		{ID: 3, UserID: uuid.New(), Status: StatusTodo},
	}

	repo := NewMockDeadlineWatcherRepo(ctrl)
	repo.EXPECT().GetActiveTasksWithinDeadline(gomock.Any(), gomock.Any(), gomock.Any()).Return(due, nil)
	repo.EXPECT().UpdateDeadlineNotified(gomock.Any(), int64(1), int64(3)).Return(nil)

	ep := NewMockEventPublisher(ctrl)
	ep.EXPECT().Publish(gomock.Any(), gomock.Any()).Times(3).DoAndReturn(func(_ context.Context, e TaskEvent) error {
		if e.TaskID == 2 {
			return errors.New("publish failed")
		}
		return nil
	})

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	w := NewDeadlineWatcher(repo, ep, DeadlineWatcherConfig{}, time.Now, log)

	if err := w.checkDeadlines(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
