package tasks

import (
	"time"
	"todo-service/internal/platform/config"
)

type Auth struct {
	Endpoint string `env:"ENDPOINT" envDefault:"auth:9001"`
}

type Cache struct {
	TTL time.Duration `env:"TTL"`
}

type Config struct {
	config.HTTP     `envPrefix:"HTTP_"`
	config.Postgres `envPrefix:"POSTGRES_"`
	config.Mongo    `envPrefix:"MONGO_"`
	config.Redis    `envPrefix:"REDIS_"`
	config.Nats     `envPrefix:"NATS_"`
	config.Log      `envPrefix:"LOG_"`

	Auth  Auth  `envPrefix:"AUTH_"`
	Cache Cache `envPrefix:"CACHE_"`
}
