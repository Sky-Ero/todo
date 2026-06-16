package tasks

import (
	"context"
	"time"
	"todo-service/internal/platform/logger"

	"github.com/google/uuid"
)

//go:generate go tool mockgen -source=usecase.go -destination=mock_usecase_test.go -package=tasks

type TaskService interface {
	Create(ctx context.Context, params CreateTaskParams) (Task, error)
	GetByID(ctx context.Context, id int64) (Task, error)
	List(ctx context.Context, f TaskFilter, p Page) ([]Task, int, error)
	Update(ctx context.Context, params UpdateTaskParams) (oldTask Task, newTask Task, err error)
	Delete(ctx context.Context, id int64) error
}

type NoteService interface {
	Add(ctx context.Context, p AddNoteParams) (Note, error)
	GetByID(ctx context.Context, noteID string) (Note, error)
	GetByTaskID(ctx context.Context, taskID int64) ([]Note, error)
	Delete(ctx context.Context, noteID string) error
	DeleteByTaskID(ctx context.Context, taskID int64) error
}

type EventPublisher interface {
	Publish(ctx context.Context, event TaskEvent) error
}

type UseCase struct {
	taskService TaskService
	noteService NoteService
	eventPub    EventPublisher
	clock       func() time.Time
}

func NewUseCase(taskService TaskService, noteService NoteService, eventPub EventPublisher, clock func() time.Time) *UseCase {
	return &UseCase{taskService: taskService, noteService: noteService, eventPub: eventPub, clock: clock}
}

func (u *UseCase) GetTaskByID(ctx context.Context, id int64, userID uuid.UUID) (Task, []Note, error) {
	task, err := u.taskService.GetByID(ctx, id)
	if err != nil {
		return Task{}, nil, err
	}

	if task.UserID != userID {
		return Task{}, nil, ErrTaskNotFound
	}

	notes, err := u.noteService.GetByTaskID(ctx, id)
	if err != nil {
		return Task{}, nil, err
	}

	return task, notes, nil
}

func (u *UseCase) ListTasks(ctx context.Context, f TaskFilter, p Page) ([]Task, int, error) {
	return u.taskService.List(ctx, f, p)
}

func (u *UseCase) CreateTask(ctx context.Context, params CreateTaskParams) (Task, error) {
	task, err := u.taskService.Create(ctx, params)
	if err != nil {
		return Task{}, err
	}

	err = u.eventPub.Publish(ctx, TaskEvent{
		ID:        uuid.New(),
		EventType: EventTaskCreated,
		TaskID:    task.ID,
		UserID:    task.UserID,
		Timestamp: u.clock(),
		Payload: TaskEventPayload{
			Title:       task.Title,
			Status:      task.Status.String(),
			Description: task.Description,
			Deadline:    task.Deadline,
		},
	})

	if err != nil {
		logger.Error(ctx, "failed to publish task created event", "task_id", task.ID, "error", err)
	}

	return task, nil
}

func (u *UseCase) UpdateTask(ctx context.Context, params UpdateTaskParams) (Task, error) {
	oldTask, newTask, err := u.taskService.Update(ctx, params)
	if err != nil {
		return Task{}, err
	}

	if newTask.Status != oldTask.Status {
		err = u.eventPub.Publish(ctx, TaskEvent{
			ID:        uuid.New(),
			EventType: EventTaskStatusChanged,
			TaskID:    newTask.ID,
			UserID:    newTask.UserID,
			Timestamp: u.clock(),
			Payload: TaskEventPayload{
				Title:       newTask.Title,
				Status:      newTask.Status.String(),
				Description: newTask.Description,
				Deadline:    newTask.Deadline,
			},
		})
	}
	if err != nil {
		logger.Error(ctx, "failed to publish task updated event", "task_id", newTask.ID, "error", err)
	}

	return newTask, nil
}

func (u *UseCase) AddNote(ctx context.Context, params AddNoteParams) (Note, error) {
	task, err := u.taskService.GetByID(ctx, params.TaskID)
	if err != nil {
		return Note{}, err
	}

	if task.UserID != params.AuthorID {
		return Note{}, ErrTaskNotFound
	}

	return u.noteService.Add(ctx, params)
}

func (u *UseCase) DeleteNote(ctx context.Context, noteID string, userID uuid.UUID) error {
	note, err := u.noteService.GetByID(ctx, noteID)
	if err != nil {
		return err
	}

	if note.AuthorID != userID {
		return ErrNoteNotFound
	}

	return u.noteService.Delete(ctx, noteID)
}

func (u *UseCase) GetNotesByTaskID(ctx context.Context, taskID int64, userID uuid.UUID) ([]Note, error) {
	task, err := u.taskService.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}

	if task.UserID != userID {
		return nil, ErrTaskNotFound
	}

	return u.noteService.GetByTaskID(ctx, taskID)
}

func (u *UseCase) DeleteTask(ctx context.Context, id int64, userID uuid.UUID) error {
	task, err := u.taskService.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if task.UserID != userID {
		return ErrTaskNotFound
	}

	// Just praying that this will be atomic, otherwise we can end up with orphaned notes
	err = u.taskService.Delete(ctx, id)
	if err != nil {
		return err
	}

	err = u.noteService.DeleteByTaskID(ctx, id)
	if err != nil {
		logger.Error(ctx, "failed to delete notes for task", "task_id", id, "error", err)
		return err
	}

	err = u.eventPub.Publish(ctx, TaskEvent{
		ID:        uuid.New(),
		EventType: EventTaskDeleted,
		TaskID:    id,
		UserID:    task.UserID,
		Timestamp: u.clock(),
		Payload: TaskEventPayload{
			Title:       task.Title,
			Status:      task.Status.String(),
			Description: task.Description,
			Deadline:    task.Deadline,
		},
	},
	)

	if err != nil {
		logger.Error(ctx, "failed to publish task deleted event", "task_id", id, "error", err)
	}
	return nil
}
