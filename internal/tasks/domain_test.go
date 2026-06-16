package tasks

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestNewTask(t *testing.T) {
	uid := uuid.New()

	if _, err := NewTask(uid, "", "desc", nil); !errors.Is(err, ErrInvalidTitle) {
		t.Errorf("empty title: want ErrInvalidTitle, got %v", err)
	}

	if _, err := NewTask(uid, strings.Repeat("a", 256), "", nil); !errors.Is(err, ErrInvalidTitle) {
		t.Errorf("too-long title: want ErrInvalidTitle, got %v", err)
	}

	task, err := NewTask(uid, "buy milk", "", nil)
	if err != nil {
		t.Fatalf("valid task: unexpected error %v", err)
	}
	if task.Status != StatusTodo {
		t.Errorf("new task: want default status %q, got %q", StatusTodo, task.Status)
	}
}
