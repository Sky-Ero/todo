package tasks

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type TaskRepository interface {
	Create(ctx context.Context, task Task) (Task, error)
	List(ctx context.Context, f TaskFilter, p Page) ([]Task, int, error)
	GetByID(ctx context.Context, id int64) (Task, error)
	Update(ctx context.Context, task Task) (Task, error)
	Delete(ctx context.Context, id int64) error
}

type taskService struct {
	repo  TaskRepository
	clock func() time.Time
}

func NewService(repo TaskRepository, clock func() time.Time) *taskService {
	return &taskService{repo: repo, clock: clock}
}

func (s *taskService) GetByID(ctx context.Context, id int64) (Task, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *taskService) List(ctx context.Context, f TaskFilter, p Page) ([]Task, int, error) {
	return s.repo.List(ctx, f, p)
}

type CreateTaskParams struct {
	UserID      uuid.UUID
	Title       string
	Description string
	Deadline    *time.Time
}

func (s *taskService) Create(ctx context.Context, params CreateTaskParams) (Task, error) {
	task, err := NewTask(params.UserID, params.Title, params.Description, params.Deadline)

	if err != nil {
		return Task{}, err
	}

	now := s.clock()
	task.CreatedAt = now
	task.UpdatedAt = now

	return s.repo.Create(ctx, task)
}

type UpdateTaskParams struct {
	ID          int64
	UserID      uuid.UUID
	Title       *string
	Description *string
	Status      *TaskStatus
	Deadline    **time.Time
}

func (s *taskService) Update(ctx context.Context, params UpdateTaskParams) (oldTask Task, newTask Task, err error) {
	task, err := s.repo.GetByID(ctx, params.ID)
	oldTask = task

	if err != nil {
		return Task{}, Task{}, err
	}

	if task.UserID != params.UserID {
		return Task{}, Task{}, ErrTaskNotFound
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
		task.Deadline = *params.Deadline
	}
	task.UpdatedAt = s.clock()

	if err := task.ValidateTask(); err != nil {
		return Task{}, Task{}, err
	}

	newTask, err = s.repo.Update(ctx, task)
	if err != nil {
		return Task{}, Task{}, err
	}

	return oldTask, newTask, err
}

func (s *taskService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

type NoteRepository interface {
	Create(ctx context.Context, note Note) (Note, error)
	GetByID(ctx context.Context, noteID string) (Note, error)
	GetByTaskID(ctx context.Context, taskID int64) ([]Note, error)
	DeleteByID(ctx context.Context, noteID string) error
	DeleteByTaskID(ctx context.Context, taskID int64) error
}

type noteService struct {
	repo  NoteRepository
	clock func() time.Time
}

func NewNoteService(repo NoteRepository, clock func() time.Time) *noteService {
	return &noteService{repo: repo, clock: clock}
}

type AddNoteParams struct {
	TaskID   int64
	AuthorID uuid.UUID
	Text     string
}

func (s *noteService) Add(ctx context.Context, p AddNoteParams) (Note, error) {
	note := Note{TaskID: p.TaskID, AuthorID: p.AuthorID, Text: p.Text, CreatedAt: s.clock()}

	return s.repo.Create(ctx, note)
}

func (s *noteService) GetByID(ctx context.Context, noteID string) (Note, error) {
	return s.repo.GetByID(ctx, noteID)
}

func (s *noteService) GetByTaskID(ctx context.Context, taskID int64) ([]Note, error) {
	return s.repo.GetByTaskID(ctx, taskID)
}

func (s *noteService) Delete(ctx context.Context, noteID string) error {
	return s.repo.DeleteByID(ctx, noteID)
}

func (s *noteService) DeleteByTaskID(ctx context.Context, taskID int64) error {
	return s.repo.DeleteByTaskID(ctx, taskID)
}
