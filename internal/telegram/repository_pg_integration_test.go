//go:build integration

package telegram

import (
	"context"
	"testing"

	"todo-service/internal/testsupport"
	"todo-service/migrations"

	"github.com/google/uuid"
)

func TestPgRepo_LinkAndChatID(t *testing.T) {
	repo := NewRepository(testsupport.StartPostgres(t, migrations.TelegramFS))
	ctx := context.Background()
	user := uuid.New()

	if _, ok, err := repo.ChatID(ctx, user); err != nil || ok {
		t.Fatalf("unlinked user: want (_, false, nil), got (_, %v, %v)", ok, err)
	}

	if err := repo.Link(ctx, user, 111); err != nil {
		t.Fatalf("link: %v", err)
	}

	chatID, ok, err := repo.ChatID(ctx, user)
	if err != nil || !ok || chatID != 111 {
		t.Fatalf("after link: want (111, true, nil), got (%d, %v, %v)", chatID, ok, err)
	}
}

func TestPgRepo_LinkOverwritesChat(t *testing.T) {
	repo := NewRepository(testsupport.StartPostgres(t, migrations.TelegramFS))
	ctx := context.Background()
	user := uuid.New()

	if err := repo.Link(ctx, user, 111); err != nil {
		t.Fatalf("first link: %v", err)
	}
	// Re-linking the same user (e.g. from another chat) must overwrite, not error.
	if err := repo.Link(ctx, user, 222); err != nil {
		t.Fatalf("second link: %v", err)
	}

	chatID, ok, err := repo.ChatID(ctx, user)
	if err != nil || !ok || chatID != 222 {
		t.Fatalf("want overwritten chat 222, got (%d, %v, %v)", chatID, ok, err)
	}
}
