package telegram

import (
	"time"

	"todo-service/internal/platform/config"
)

type Auth struct {
	Endpoint string `env:"ENDPOINT" envDefault:"auth:9001"`
}

type BotConfig struct {
	Token    string `env:"BOT_TOKEN"`
	Username string `env:"BOT_USERNAME"`
}

type Config struct {
	HTTP     config.HTTP     `envPrefix:"HTTP_"`
	Postgres config.Postgres `envPrefix:"POSTGRES_"`
	Redis    config.Redis    `envPrefix:"REDIS_"`
	Nats     config.Nats     `envPrefix:"NATS_"`
	Log      config.Log      `envPrefix:"LOG_"`

	Auth Auth      `envPrefix:"AUTH_"`
	Bot  BotConfig `envPrefix:"TELEGRAM_"`

	LinkTokenTTL time.Duration `env:"LINK_TOKEN_TTL" envDefault:"15m"`
}
