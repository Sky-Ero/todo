package auth

import (
	"time"
	"todo-service/internal/platform/config"
)

type JWT struct {
	Secret     string        `env:"SECRET" envDefault:"supersecretkey123456789012345678901234567890123456789012345678901234567"`
	Expiration time.Duration `env:"EXPIRATION" envDefault:"1h"`
}

type GRPC struct {
	Port int `env:"PORT" envDefault:"9001"`
}

type Config struct {
	Postgres config.Postgres `envPrefix:"POSTGRES_"`
	Log      config.Log      `envPrefix:"LOG_"`
	HTTP     config.HTTP     `envPrefix:"HTTP_"`
	JWT      JWT             `envPrefix:"JWT_"`
	GRPC     GRPC            `envPrefix:"GRPC_"`
}
