//go:build integration

package tasks

import (
	"context"
	"errors"
	"testing"

	"todo-service/internal/testsupport"

	"github.com/google/uuid"
)

func TestMongoNoteRepo_CRUD(t *testing.T) {
	repo := NewNoteRepository(testsupport.StartMongo(t, "notes"))
	ctx := context.Background()
	author := uuid.New()

	first, err := repo.Create(ctx, Note{TaskID: 1, AuthorID: author, Text: "first"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if first.ID == "" || first.CreatedAt.IsZero() {
		t.Fatalf("Create must assign id and created_at: %+v", first)
	}
	if _, err := repo.Create(ctx, Note{TaskID: 1, AuthorID: author, Text: "second"}); err != nil {
		t.Fatalf("create second: %v", err)
	}
	// A note on another task, to make sure GetByTaskID is scoped.
	if _, err := repo.Create(ctx, Note{TaskID: 2, AuthorID: author, Text: "other task"}); err != nil {
		t.Fatalf("create other: %v", err)
	}

	notes, err := repo.GetByTaskID(ctx, 1)
	if err != nil {
		t.Fatalf("get by task: %v", err)
	}
	if len(notes) != 2 {
		t.Fatalf("want 2 notes for task 1, got %d", len(notes))
	}
	if notes[0].Text != "first" || notes[1].Text != "second" {
		t.Fatalf("notes not sorted by created_at: %+v", notes)
	}

	got, err := repo.GetByID(ctx, first.ID)
	if err != nil {
		t.Fatalf("get by id: %v", err)
	}
	if got.Text != "first" || got.AuthorID != author {
		t.Fatalf("unexpected note: %+v", got)
	}

	if err := repo.DeleteByID(ctx, first.ID); err != nil {
		t.Fatalf("delete by id: %v", err)
	}
	if _, err := repo.GetByID(ctx, first.ID); !errors.Is(err, ErrNoteNotFound) {
		t.Fatalf("want ErrNoteNotFound after delete, got %v", err)
	}
	if err := repo.DeleteByID(ctx, first.ID); !errors.Is(err, ErrNoteNotFound) {
		t.Fatalf("delete missing: want ErrNoteNotFound, got %v", err)
	}

	if err := repo.DeleteByTaskID(ctx, 1); err != nil {
		t.Fatalf("delete by task: %v", err)
	}
	remaining, err := repo.GetByTaskID(ctx, 1)
	if err != nil {
		t.Fatalf("get by task after cascade: %v", err)
	}
	if len(remaining) != 0 {
		t.Fatalf("task 1 notes should be gone, got %d", len(remaining))
	}
}

func TestMongoNoteRepo_GetMissing(t *testing.T) {
	repo := NewNoteRepository(testsupport.StartMongo(t, "notes"))
	ctx := context.Background()

	if _, err := repo.GetByID(ctx, "nonexistent"); !errors.Is(err, ErrNoteNotFound) {
		t.Fatalf("want ErrNoteNotFound, got %v", err)
	}
}
