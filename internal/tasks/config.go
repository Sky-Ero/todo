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
	HTTP     config.HTTP     `envPrefix:"HTTP_"`
	Postgres config.Postgres `envPrefix:"POSTGRES_"`
	Mongo    config.Mongo    `envPrefix:"MONGO_"`
	Redis    config.Redis    `envPrefix:"REDIS_"`
	Nats     config.Nats     `envPrefix:"NATS_"`
	Log      config.Log      `envPrefix:"LOG_"`

	Auth  Auth  `envPrefix:"AUTH_"`
	Cache Cache `envPrefix:"CACHE_"`
}
