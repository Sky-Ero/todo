//go:build integration

package tasks

import (
	"context"
	"errors"
	"testing"
	"time"

	"todo-service/internal/testsupport"
	"todo-service/migrations"

	"github.com/google/uuid"
)

func newTask(userID uuid.UUID, title string) Task {
	now := time.Now().UTC().Truncate(time.Millisecond)
	return Task{
		UserID:    userID,
		Title:     title,
		Status:    StatusTodo,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func TestPgTaskRepo_CreateGetUpdateDelete(t *testing.T) {
	repo := NewRepository(testsupport.StartPostgres(t, migrations.TasksFS))
	ctx := context.Background()
	user := uuid.New()

	created, err := repo.Create(ctx, newTask(user, "buy milk"))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == 0 {
		t.Fatal("expected Create to assign an ID")
	}

	got, err := repo.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("get by id: %v", err)
	}
	if got.Title != "buy milk" || got.Status != StatusTodo || got.UserID != user {
		t.Fatalf("unexpected task: %+v", got)
	}

	upd := created
	upd.Title = "buy oat milk"
	upd.Status = StatusInProgress
	upd.UpdatedAt = time.Now().UTC().Truncate(time.Millisecond)
	if _, err := repo.Update(ctx, upd); err != nil {
		t.Fatalf("update: %v", err)
	}
	got, _ = repo.GetByID(ctx, created.ID)
	if got.Title != "buy oat milk" || got.Status != StatusInProgress {
		t.Fatalf("update not persisted: %+v", got)
	}

	if err := repo.Delete(ctx, created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := repo.GetByID(ctx, created.ID); !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("want ErrTaskNotFound after delete, got %v", err)
	}
}

func TestPgTaskRepo_NotFoundAndForeignUser(t *testing.T) {
	repo := NewRepository(testsupport.StartPostgres(t, migrations.TasksFS))
	ctx := context.Background()

	if _, err := repo.GetByID(ctx, 999999); !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("get missing: want ErrTaskNotFound, got %v", err)
	}
	if err := repo.Delete(ctx, 999999); !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("delete missing: want ErrTaskNotFound, got %v", err)
	}

	owner := uuid.New()
	created, err := repo.Create(ctx, newTask(owner, "private"))
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	// Update guards on user_id: a foreign user must not be able to touch it.
	foreign := created
	foreign.UserID = uuid.New()
	foreign.Title = "hijacked"
	if _, err := repo.Update(ctx, foreign); !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("foreign update: want ErrTaskNotFound, got %v", err)
	}
}

func TestPgTaskRepo_ListFiltersByUserAndStatus(t *testing.T) {
	repo := NewRepository(testsupport.StartPostgres(t, migrations.TasksFS))
	ctx := context.Background()
	alice, bob := uuid.New(), uuid.New()

	mustCreate(t, repo, newTask(alice, "alice todo"))
	inProg := newTask(alice, "alice in progress")
	inProg.Status = StatusInProgress
	mustCreate(t, repo, inProg)
	mustCreate(t, repo, newTask(bob, "bob todo"))

	page := Page{Limit: 20, Offset: 0}

	all, total, err := repo.List(ctx, TaskFilter{UserID: alice}, page)
	if err != nil {
		t.Fatalf("list alice: %v", err)
	}
	if total != 2 || len(all) != 2 {
		t.Fatalf("alice should see 2 tasks, got total=%d len=%d", total, len(all))
	}

	status := StatusInProgress
	filtered, total, err := repo.List(ctx, TaskFilter{UserID: alice, Status: &status}, page)
	if err != nil {
		t.Fatalf("list filtered: %v", err)
	}
	if total != 1 || len(filtered) != 1 || filtered[0].Title != "alice in progress" {
		t.Fatalf("status filter wrong: total=%d items=%+v", total, filtered)
	}

	// Bob's tasks are invisible to Alice.
	bobList, bobTotal, err := repo.List(ctx, TaskFilter{UserID: bob}, page)
	if err != nil {
		t.Fatalf("list bob: %v", err)
	}
	if bobTotal != 1 || len(bobList) != 1 || bobList[0].Title != "bob todo" {
		t.Fatalf("bob isolation wrong: total=%d items=%+v", bobTotal, bobList)
	}
}

func mustCreate(t *testing.T, repo *pgTaskRepository, task Task) {
	t.Helper()
	if _, err := repo.Create(context.Background(), task); err != nil {
		t.Fatalf("create %q: %v", task.Title, err)
	}
}
