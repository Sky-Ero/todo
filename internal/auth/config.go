package auth

import (
	"time"
	"todo-service/internal/platform/config"
)

type JWT struct {
	Secret     string        `env:"SECRET"`
	Expiration time.Duration `env:"EXPIRATION" envDefault:"1h"`
}

type GRPC struct {
	Port int `env:"PORT" envDefault:"9001"`
}

type Cache struct {
	TTL time.Duration `env:"TTL" envDefault:"5m"`
}

type Config struct {
	Postgres config.Postgres `envPrefix:"POSTGRES_"`
	Redis    config.Redis    `envPrefix:"REDIS_"`
	Log      config.Log      `envPrefix:"LOG_"`
	HTTP     config.HTTP     `envPrefix:"HTTP_"`
	JWT      JWT             `envPrefix:"JWT_"`
	GRPC     GRPC            `envPrefix:"GRPC_"`
	Cache    Cache           `envPrefix:"CACHE_"`
}
