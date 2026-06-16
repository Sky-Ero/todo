package jwt

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestHS256Signer_RoundTrip(t *testing.T) {
	s := NewHS256Signer("a-test-secret", time.Hour)
	id := uuid.New()

	tok, err := s.SignAccess(id)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}

	got, err := s.VerifyToken(context.Background(), tok)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if got != id {
		t.Errorf("round trip: want %s, got %s", id, got)
	}
}

func TestHS256Signer_Expired(t *testing.T) {
	s := NewHS256Signer("a-test-secret", -time.Hour) // already expired
	tok, _ := s.SignAccess(uuid.New())

	if _, err := s.VerifyToken(context.Background(), tok); !errors.Is(err, ErrTokenExpired) {
		t.Fatalf("want ErrTokenExpired, got %v", err)
	}
}

func TestHS256Signer_WrongSecret(t *testing.T) {
	tok, _ := NewHS256Signer("secret-a", time.Hour).SignAccess(uuid.New())

	got, err := NewHS256Signer("secret-b", time.Hour).VerifyToken(context.Background(), tok)
	if err == nil {
		t.Fatal("want error verifying with the wrong secret")
	}
	if got != uuid.Nil {
		t.Errorf("want Nil uuid on failure, got %s", got)
	}
}
