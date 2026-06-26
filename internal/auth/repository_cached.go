package auth

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"todo-service/internal/platform/logger"
	"todo-service/internal/platform/metrics"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type cachedProfileRepository struct {
	repo profileRepo
	rdb  *redis.Client
	ttl  time.Duration
}

func NewCachedProfileRepository(repo profileRepo, rdb *redis.Client, ttl time.Duration) *cachedProfileRepository {
	return &cachedProfileRepository{repo: repo, rdb: rdb, ttl: ttl}
}

func userCacheKey(id uuid.UUID) string {
	return "user:id:" + id.String()
}

func (r *cachedProfileRepository) GetByID(ctx context.Context, id uuid.UUID) (*User, error) {
	key := userCacheKey(id)

	bytes, err := r.rdb.Get(ctx, key).Bytes()
	if err == nil {
		var user User
		if json.Unmarshal(bytes, &user) == nil {
			metrics.CacheHit("profile")
			return &user, nil
		}
		logger.Warn(ctx, "failed to unmarshal user from cache", "user_id", id, "error", err)
	}
	if err != nil && !errors.Is(err, redis.Nil) {
		return nil, err
	}
	if errors.Is(err, redis.Nil) {
		metrics.CacheMiss("profile")
		logger.Debug(ctx, "cache miss for user", "user_id", id)
	}

	user, err := r.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// the profile path never reads the hash, so keep the secret out of Redis
	cached := *user
	cached.PasswordHash = ""
	if bytes, err := json.Marshal(cached); err == nil {
		if status := r.rdb.Set(ctx, key, bytes, r.ttl); status.Err() != nil {
			logger.Warn(ctx, "failed to set user in cache", "user_id", id, "error", status.Err())
		}
	}

	return user, nil
}
