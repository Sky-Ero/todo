package tasks

import (
	"errors"
	"time"
	"unicode/utf8"
)

var (
	ErrTaskNotFound      = errors.New("task not found")
	ErrInvalidTitle      = errors.New("invalid title")
	ErrInvalidTaskStatus = errors.New("invalid task status")
)

type TaskStatus string

const (
	StatusPending    TaskStatus = "pending"
	StatusInProgress TaskStatus = "in_progress"
	StatusCompleted  TaskStatus = "completed"
)

func (s TaskStatus) isValid() bool {
	switch s {
	case StatusPending, StatusInProgress, StatusCompleted:
		return true
	}
	return false
}

// We are doing anemic model here just because we don't have any complex business logic related to tasks yet.
type Task struct {
	ID          int64      `db:"id"`
	UserID      int64      `db:"user_id"`
	Title       string     `db:"title"`
	Description string     `db:"description"`
	Status      TaskStatus `db:"status"`
	Deadline    *time.Time `db:"deadline"`
	CreatedAt   time.Time  `db:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at"`
}

const maxTitleLength = 255

func NewTask(userID int64, title, description string, deadline *time.Time) (Task, error) {

	task := Task{
		UserID:      userID,
		Title:       title,
		Description: description,
		Status:      StatusPending, // Default status for new tasks
		Deadline:    deadline,
	}

	if err := task.ValidateTask(); err != nil {
		return Task{}, err
	}

	return task, nil
}

func (t Task) ValidateTask() error {
	var errs []error

	if t.Title == "" || utf8.RuneCountInString(t.Title) > maxTitleLength {
		errs = append(errs, ErrInvalidTitle)
	}
	if !t.Status.isValid() {
		errs = append(errs, ErrInvalidTaskStatus)
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}

	return nil
}
