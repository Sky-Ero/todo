package redis

import (
	"context"
	"time"
	"todo-service/internal/platform/config"

	"github.com/redis/go-redis/v9"
)

type Redis struct {
	rdb *redis.Client
}

func NewRedisClient(cfg *config.Redis) *Redis {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})
	return &Redis{rdb: rdb}
}

func (r *Redis) RDB() *redis.Client {
	return r.rdb
}

func (r *Redis) Close() error {
	return r.rdb.Close()
}

func (r *Redis) Ping() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return r.rdb.Ping(ctx).Err()
}
