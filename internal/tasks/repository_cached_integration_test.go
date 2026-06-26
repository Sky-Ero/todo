//go:build integration

package tasks

import (
	"context"
	"testing"
	"time"

	"todo-service/internal/testsupport"

	"github.com/google/uuid"
)

type fakeTaskRepo struct {
	tasks     []Task
	listCalls int
	getCalls  int
}

func (f *fakeTaskRepo) Create(_ context.Context, task Task) (Task, error) {
	task.ID = int64(len(f.tasks) + 1)
	f.tasks = append(f.tasks, task)
	return task, nil
}

func (f *fakeTaskRepo) List(_ context.Context, _ TaskFilter, _ Page) ([]Task, int, error) {
	f.listCalls++
	return f.tasks, len(f.tasks), nil
}

func (f *fakeTaskRepo) GetByID(_ context.Context, id int64) (Task, error) {
	f.getCalls++
	for _, t := range f.tasks {
		if t.ID == id {
			return t, nil
		}
	}
	return Task{}, ErrTaskNotFound
}

func (f *fakeTaskRepo) Update(_ context.Context, task Task) (Task, error) {
	for i, t := range f.tasks {
		if t.ID == task.ID {
			f.tasks[i] = task
			return task, nil
		}
	}
	return Task{}, ErrTaskNotFound
}

func (f *fakeTaskRepo) Delete(_ context.Context, id int64) error {
	for i, t := range f.tasks {
		if t.ID == id {
			f.tasks = append(f.tasks[:i], f.tasks[i+1:]...)
			return nil
		}
	}
	return ErrTaskNotFound
}

func TestCachedRepo_ListCacheAndInvalidation(t *testing.T) {
	rdb := testsupport.StartRedis(t)
	ctx := context.Background()
	user := uuid.New()

	fake := &fakeTaskRepo{tasks: []Task{{ID: 1, UserID: user, Title: "a"}}}
	repo := NewCachedRepository(fake, rdb, time.Minute)

	filter := TaskFilter{UserID: user}
	page := Page{Limit: 20, Offset: 0}

	// Cold call: cache miss, DB hit.
	if _, total, err := repo.List(ctx, filter, page); err != nil || total != 1 {
		t.Fatalf("first list: total=%d err=%v", total, err)
	}
	if fake.listCalls != 1 {
		t.Fatalf("want 1 DB call after cold list, got %d", fake.listCalls)
	}

	// Warm call: served from cache, DB untouched.
	if _, _, err := repo.List(ctx, filter, page); err != nil {
		t.Fatalf("second list: %v", err)
	}
	if fake.listCalls != 1 {
		t.Fatalf("expected cache hit, DB was called %d times", fake.listCalls)
	}

	// A write bumps the user's version key, orphaning the old cached list.
	if _, err := repo.Create(ctx, Task{UserID: user, Title: "b"}); err != nil {
		t.Fatalf("create: %v", err)
	}

	// Next list misses under the new version and returns fresh data.
	if _, total, err := repo.List(ctx, filter, page); err != nil || total != 2 {
		t.Fatalf("post-invalidation list: total=%d err=%v", total, err)
	}
	if fake.listCalls != 2 {
		t.Fatalf("want 2 DB calls after invalidation, got %d", fake.listCalls)
	}
}

func TestCachedRepo_GetByIDCacheAndInvalidation(t *testing.T) {
	rdb := testsupport.StartRedis(t)
	ctx := context.Background()
	user := uuid.New()

	fake := &fakeTaskRepo{tasks: []Task{{ID: 1, UserID: user, Title: "a", Status: StatusTodo}}}
	repo := NewCachedRepository(fake, rdb, time.Minute)

	if _, err := repo.GetByID(ctx, 1); err != nil {
		t.Fatalf("first get: %v", err)
	}
	if fake.getCalls != 1 {
		t.Fatalf("want 1 DB call after cold get, got %d", fake.getCalls)
	}

	if _, err := repo.GetByID(ctx, 1); err != nil {
		t.Fatalf("second get: %v", err)
	}
	if fake.getCalls != 1 {
		t.Fatalf("expected cache hit, DB was called %d times", fake.getCalls)
	}

	// Update drops the per-task cache entry.
	upd := Task{ID: 1, UserID: user, Title: "a2", Status: StatusInProgress}
	if _, err := repo.Update(ctx, upd); err != nil {
		t.Fatalf("update: %v", err)
	}

	got, err := repo.GetByID(ctx, 1)
	if err != nil {
		t.Fatalf("get after update: %v", err)
	}
	if got.Title != "a2" {
		t.Fatalf("want fresh title a2, got %q", got.Title)
	}
	if fake.getCalls != 2 {
		t.Fatalf("want 2 DB calls after invalidation, got %d", fake.getCalls)
	}
}
