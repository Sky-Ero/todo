//go:build integration

package telegram

import (
	"context"
	"errors"
	"testing"
	"time"

	"todo-service/internal/testsupport"

	"github.com/google/uuid"
)

func TestTokenStore_MintRedeemOnce(t *testing.T) {
	store := NewTokenStore(testsupport.StartRedis(t), time.Minute)
	ctx := context.Background()
	user := uuid.New()

	token, err := store.Mint(ctx, user)
	if err != nil {
		t.Fatalf("mint: %v", err)
	}

	got, err := store.Redeem(ctx, token)
	if err != nil {
		t.Fatalf("redeem: %v", err)
	}
	if got != user {
		t.Fatalf("redeem returned %s, want %s", got, user)
	}

	// One-time: a second redeem of the same token must fail.
	if _, err := store.Redeem(ctx, token); !errors.Is(err, ErrLinkTokenInvalid) {
		t.Fatalf("second redeem: want ErrLinkTokenInvalid, got %v", err)
	}
}

func TestTokenStore_RedeemUnknown(t *testing.T) {
	store := NewTokenStore(testsupport.StartRedis(t), time.Minute)

	if _, err := store.Redeem(context.Background(), "nope"); !errors.Is(err, ErrLinkTokenInvalid) {
		t.Fatalf("unknown token: want ErrLinkTokenInvalid, got %v", err)
	}
}

func TestTokenStore_Expiry(t *testing.T) {
	store := NewTokenStore(testsupport.StartRedis(t), 50*time.Millisecond)
	ctx := context.Background()

	token, err := store.Mint(ctx, uuid.New())
	if err != nil {
		t.Fatalf("mint: %v", err)
	}

	time.Sleep(150 * time.Millisecond)

	if _, err := store.Redeem(ctx, token); !errors.Is(err, ErrLinkTokenInvalid) {
		t.Fatalf("expired token: want ErrLinkTokenInvalid, got %v", err)
	}
}
