package tasks

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
)

func TestUseCase_GetTaskByID_foreignUserHidden(t *testing.T) {
	ctrl := gomock.NewController(t)
	owner, other := uuid.New(), uuid.New()

	ts := NewMockTaskService(ctrl)
	ts.EXPECT().GetByID(gomock.Any(), int64(1)).Return(Task{ID: 1, UserID: owner}, nil)
	// notes must never be fetched for a task that isn't yours

	uc := NewUseCase(ts, NewMockNoteService(ctrl), NewMockEventPublisher(ctrl), time.Now)

	if _, _, err := uc.GetTaskByID(context.Background(), 1, other); !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("foreign task: want ErrTaskNotFound, got %v", err)
	}
}

func TestUseCase_DeleteTask_cascadesAndPublishes(t *testing.T) {
	ctrl := gomock.NewController(t)
	owner := uuid.New()

	ts := NewMockTaskService(ctrl)
	ns := NewMockNoteService(ctrl)
	ep := NewMockEventPublisher(ctrl)

	ts.EXPECT().GetByID(gomock.Any(), int64(7)).Return(Task{ID: 7, UserID: owner}, nil)
	ts.EXPECT().Delete(gomock.Any(), int64(7)).Return(nil)
	ns.EXPECT().DeleteByTaskID(gomock.Any(), int64(7)).Return(nil)
	ep.EXPECT().Publish(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, e TaskEvent) error {
		if e.EventType != EventTaskDeleted {
			t.Errorf("want %s event, got %s", EventTaskDeleted, e.EventType)
		}
		return nil
	})

	uc := NewUseCase(ts, ns, ep, time.Now)
	if err := uc.DeleteTask(context.Background(), 7, owner); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUseCase_DeleteTask_foreignUserNoSideEffects(t *testing.T) {
	ctrl := gomock.NewController(t)
	owner, other := uuid.New(), uuid.New()

	ts := NewMockTaskService(ctrl)
	ts.EXPECT().GetByID(gomock.Any(), int64(7)).Return(Task{ID: 7, UserID: owner}, nil)
	// no Delete / DeleteByTaskID / Publish expected: the controller fails the
	// test if any of them is called for someone else's task

	uc := NewUseCase(ts, NewMockNoteService(ctrl), NewMockEventPublisher(ctrl), time.Now)
	if err := uc.DeleteTask(context.Background(), 7, other); !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("want ErrTaskNotFound, got %v", err)
	}
}

func TestUseCase_UpdateTask_publishesOnlyOnStatusChange(t *testing.T) {
	owner := uuid.New()

	t.Run("status changed", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		ts := NewMockTaskService(ctrl)
		ep := NewMockEventPublisher(ctrl)

		ts.EXPECT().Update(gomock.Any(), gomock.Any()).Return(
			Task{ID: 1, UserID: owner, Status: StatusTodo},
			Task{ID: 1, UserID: owner, Status: StatusFinished},
			nil,
		)
		ep.EXPECT().Publish(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, e TaskEvent) error {
			if e.EventType != EventTaskStatusChanged {
				t.Errorf("want %s event, got %s", EventTaskStatusChanged, e.EventType)
			}
			return nil
		})

		uc := NewUseCase(ts, NewMockNoteService(ctrl), ep, time.Now)
		if _, err := uc.UpdateTask(context.Background(), UpdateTaskParams{ID: 1, UserID: owner}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("status unchanged", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		ts := NewMockTaskService(ctrl)
		ep := NewMockEventPublisher(ctrl) // no Publish expected

		ts.EXPECT().Update(gomock.Any(), gomock.Any()).Return(
			Task{ID: 1, UserID: owner, Status: StatusTodo},
			Task{ID: 1, UserID: owner, Status: StatusTodo},
			nil,
		)

		uc := NewUseCase(ts, NewMockNoteService(ctrl), ep, time.Now)
		if _, err := uc.UpdateTask(context.Background(), UpdateTaskParams{ID: 1, UserID: owner}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}

func TestUseCase_DeleteNote_foreignAuthorHidden(t *testing.T) {
	ctrl := gomock.NewController(t)
	owner, other := uuid.New(), uuid.New()

	ns := NewMockNoteService(ctrl)
	ns.EXPECT().GetByID(gomock.Any(), "n1").Return(Note{ID: "n1", AuthorID: owner}, nil)
	// no Delete expected for a note authored by someone else

	uc := NewUseCase(NewMockTaskService(ctrl), ns, NewMockEventPublisher(ctrl), time.Now)
	if err := uc.DeleteNote(context.Background(), "n1", other); !errors.Is(err, ErrNoteNotFound) {
		t.Fatalf("want ErrNoteNotFound, got %v", err)
	}
}
