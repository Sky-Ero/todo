//go:build integration

package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"todo-service/internal/testsupport"
	"todo-service/migrations"

	"github.com/google/uuid"
)

func newUser(email string) *User {
	return &User{
		Name:         "alice",
		Email:        email,
		PasswordHash: "hash",
		CreatedAt:    time.Now().UTC().Truncate(time.Millisecond),
	}
}

func TestPgRepo_CreateAndGet(t *testing.T) {
	repo := NewRepository(testsupport.StartPostgres(t, migrations.AuthFS))
	ctx := context.Background()

	u := newUser("alice@example.com")
	if err := repo.Create(ctx, u); err != nil {
		t.Fatalf("create: %v", err)
	}
	if u.ID == uuid.Nil {
		t.Fatal("expected Create to populate ID")
	}

	byEmail, err := repo.GetByEmail(ctx, "alice@example.com")
	if err != nil {
		t.Fatalf("get by email: %v", err)
	}
	if byEmail.ID != u.ID || byEmail.Name != "alice" || byEmail.PasswordHash != "hash" {
		t.Fatalf("unexpected user by email: %+v", byEmail)
	}
	if byEmail.IsAdmin {
		t.Error("new user must not be admin by default")
	}

	byID, err := repo.GetByID(ctx, u.ID)
	if err != nil {
		t.Fatalf("get by id: %v", err)
	}
	if byID.Email != "alice@example.com" {
		t.Fatalf("unexpected user by id: %+v", byID)
	}
}

func TestPgRepo_DuplicateEmail(t *testing.T) {
	repo := NewRepository(testsupport.StartPostgres(t, migrations.AuthFS))
	ctx := context.Background()

	if err := repo.Create(ctx, newUser("dup@example.com")); err != nil {
		t.Fatalf("first create: %v", err)
	}

	err := repo.Create(ctx, newUser("dup@example.com"))
	if !errors.Is(err, ErrEmailExists) {
		t.Fatalf("want ErrEmailExists, got %v", err)
	}
}

func TestPgRepo_NotFound(t *testing.T) {
	repo := NewRepository(testsupport.StartPostgres(t, migrations.AuthFS))
	ctx := context.Background()

	if _, err := repo.GetByEmail(ctx, "nobody@example.com"); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("get by email: want ErrUserNotFound, got %v", err)
	}
	if _, err := repo.GetByID(ctx, uuid.New()); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("get by id: want ErrUserNotFound, got %v", err)
	}
}

func TestPgRepo_RefreshTokenLifecycle(t *testing.T) {
	repo := NewRepository(testsupport.StartPostgres(t, migrations.AuthFS))
	ctx := context.Background()

	u := newUser("token@example.com")
	if err := repo.Create(ctx, u); err != nil {
		t.Fatalf("create: %v", err)
	}

	exp := time.Now().Add(time.Hour).UTC().Truncate(time.Second)
	if err := repo.Save(ctx, u.ID, "tok-1", exp); err != nil {
		t.Fatalf("save token: %v", err)
	}

	owner, gotExp, err := repo.GetOwner(ctx, "tok-1")
	if err != nil {
		t.Fatalf("get owner: %v", err)
	}
	if owner != u.ID || !gotExp.Equal(exp) {
		t.Fatalf("unexpected owner=%v exp=%v", owner, gotExp)
	}

	if err := repo.Delete(ctx, "tok-1"); err != nil {
		t.Fatalf("delete token: %v", err)
	}
	if _, _, err := repo.GetOwner(ctx, "tok-1"); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("want ErrSessionNotFound after delete, got %v", err)
	}
}
