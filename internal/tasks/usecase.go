package tasks

import (
	"context"
	"todo-service/internal/platform/logger"
)

type TaskService interface {
	Create(ctx context.Context, params CreateTaskParams) (Task, error)
	GetByID(ctx context.Context, id int64) (Task, error)
	List(ctx context.Context, f TaskFilter, p Page) ([]Task, int, error)
	Update(ctx context.Context, params UpdateTaskParams) (Task, error)
	Delete(ctx context.Context, id int64) error
}

type NoteService interface {
	Add(ctx context.Context, p AddNoteParams) (Note, error)
	GetByTaskID(ctx context.Context, taskID int64) ([]Note, error)
	DeleteByTaskID(ctx context.Context, taskID int64) error
}

type UseCase struct {
	taskService TaskService
	noteService NoteService
}

func NewUseCase(taskService TaskService, noteService NoteService) *UseCase {
	return &UseCase{taskService: taskService, noteService: noteService}
}

func (u *UseCase) GetTaskByID(ctx context.Context, id, userID int64) (Task, []Note, error) {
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
	return u.taskService.Create(ctx, params)
}

func (u *UseCase) UpdateTask(ctx context.Context, params UpdateTaskParams) (Task, error) {
	return u.taskService.Update(ctx, params)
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

func (u *UseCase) GetNotesByTaskID(ctx context.Context, taskID, userID int64) ([]Note, error) {
	task, err := u.taskService.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}

	if task.UserID != userID {
		return nil, ErrTaskNotFound
	}

	return u.noteService.GetByTaskID(ctx, taskID)
}

func (u *UseCase) DeleteTask(ctx context.Context, id, userID int64) error {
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

	return nil
}
