package tasks

import (
	"errors"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

var (
	ErrTaskNotFound      = errors.New("task not found")
	ErrNoteNotFound      = errors.New("note not found")
	ErrInvalidTitle      = errors.New("invalid title")
	ErrInvalidTaskStatus = errors.New("invalid task status")
)

type TaskStatus string

const (
	StatusTodo       TaskStatus = "todo"
	StatusInProgress TaskStatus = "in_progress"
	StatusFinished   TaskStatus = "finished"
)

func (s TaskStatus) isValid() bool {
	switch s {
	case StatusTodo, StatusInProgress, StatusFinished:
		return true
	}
	return false
}

func (s TaskStatus) String() string {
	return string(s)
}

// We are doing anemic model here just because we don't have any complex business logic related to tasks yet.
type Task struct {
	ID          int64      `db:"id"`
	UserID      uuid.UUID  `db:"user_id"`
	Title       string     `db:"title"`
	Description string     `db:"description"`
	Status      TaskStatus `db:"status"`
	Deadline    *time.Time `db:"deadline"`
	CreatedAt   time.Time  `db:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at"`
}

const maxTitleLength = 255

func NewTask(userID uuid.UUID, title, description string, deadline *time.Time) (Task, error) {

	task := Task{
		UserID:      userID,
		Title:       title,
		Description: description,
		Status:      StatusTodo, // Default status for new tasks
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

type Note struct {
	ID        string    `bson:"_id,omitempty"`
	TaskID    int64     `bson:"task_id"`
	AuthorID  uuid.UUID `bson:"author_id"`
	Text      string    `bson:"text"`
	Meta      any       `bson:"meta,omitempty"`
	CreatedAt time.Time `bson:"created_at"`
}
