package tasks

import (
	"context"
	"time"
)

type TaskRepository interface {
	CreateTask(ctx context.Context, task Task) (Task, error)
	ListTasks(ctx context.Context, f TaskFilter, p Page) ([]Task, int, error)
	GetTaskByID(ctx context.Context, id int64) (Task, error)
	UpdateTask(ctx context.Context, task Task) (Task, error)
	DeleteTask(ctx context.Context, id int64) error
}

type taskService struct {
	repo  TaskRepository
	clock func() time.Time
}

func NewService(repo TaskRepository, clock func() time.Time) *taskService {
	return &taskService{repo: repo, clock: clock}
}

type CreateTaskParams struct {
	UserID      int64
	Title       string
	Description string
	Deadline    *time.Time
}

func (s *taskService) ListTasks(ctx context.Context, f TaskFilter, p Page) ([]Task, int, error) {
	return s.repo.ListTasks(ctx, f, p)
}

func (s *taskService) CreateTask(ctx context.Context, params CreateTaskParams) (Task, error) {
	task, err := NewTask(params.UserID, params.Title, params.Description, params.Deadline)

	if err != nil {
		return Task{}, err
	}
	now := s.clock()
	task.CreatedAt = now
	task.UpdatedAt = now

	return s.repo.CreateTask(ctx, task)
}

type UpdateTaskParams struct {
	ID          int64
	UserID      int64
	Title       *string
	Description *string
	Status      *TaskStatus
	Deadline    *time.Time
}

func (s *taskService) UpdateTask(ctx context.Context, params UpdateTaskParams) (Task, error) {
	task, err := s.repo.GetTaskByID(ctx, params.ID)
	if err != nil {
		return Task{}, err
	}

	if task.UserID != params.UserID {
		return Task{}, ErrTaskNotFound
	}

	if params.Title != nil {
		task.Title = *params.Title
	}
	if params.Description != nil {
		task.Description = *params.Description
	}
	if params.Status != nil {
		task.Status = *params.Status
	}
	if params.Deadline != nil {
		task.Deadline = params.Deadline
	}
	task.UpdatedAt = s.clock()

	if err := task.ValidateTask(); err != nil {
		return Task{}, err
	}

	return s.repo.UpdateTask(ctx, task)
}

func (s *taskService) DeleteTask(ctx context.Context, id, userID int64) error {
	task, err := s.repo.GetTaskByID(ctx, id)
	if err != nil {
		return err
	}

	if task.UserID != userID {
		return ErrTaskNotFound
	}

	return s.repo.DeleteTask(ctx, id)
}

