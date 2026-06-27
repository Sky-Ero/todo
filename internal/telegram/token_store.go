package telegram

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// ErrLinkTokenInvalid means the deep-link token was never issued, already used
// or has expired — all indistinguishable to the redeemer, by design.
var ErrLinkTokenInvalid = errors.New("link token invalid or expired")

type TokenStore struct {
	rdb *redis.Client
	ttl time.Duration
}

func NewTokenStore(rdb *redis.Client, ttl time.Duration) *TokenStore {
	return &TokenStore{rdb: rdb, ttl: ttl}
}

func linkTokenKey(token string) string {
	return "tg:link:" + token
}

func (s *TokenStore) Mint(ctx context.Context, userID uuid.UUID) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	token := base64.RawURLEncoding.EncodeToString(b)

	if err := s.rdb.Set(ctx, linkTokenKey(token), userID.String(), s.ttl).Err(); err != nil {
		return "", err
	}
	return token, nil
}

// Redeem atomically reads and deletes the token, so a link works exactly once.
func (s *TokenStore) Redeem(ctx context.Context, token string) (uuid.UUID, error) {
	val, err := s.rdb.GetDel(ctx, linkTokenKey(token)).Result()
	if errors.Is(err, redis.Nil) {
		return uuid.Nil, ErrLinkTokenInvalid
	}
	if err != nil {
		return uuid.Nil, err
	}
	return uuid.Parse(val)
}
