package config

import (
	"time"

	"github.com/caarlos0/env/v11"
)

type HTTP struct {
	Port         string        `env:"PORT" envDefault:"8080"`
	ReadTimeout  time.Duration `env:"READ_TIMEOUT" envDefault:"5s"`
	WriteTimeout time.Duration `env:"WRITE_TIMEOUT" envDefault:"10s"`
	IdleTimeout  time.Duration `env:"IDLE_TIMEOUT" envDefault:"15s"`
}

type Postgres struct {
	DSN             string        `env:"DSN"`
	MaxOpenConns    int           `env:"MAX_OPEN_CONNS" envDefault:"25"`
	MaxIdleConns    int           `env:"MAX_IDLE_CONNS" envDefault:"25"`
	ConnMaxLifetime time.Duration `env:"CONN_MAX_LIFETIME" envDefault:"5m"`
}

type Mongo struct {
	URI     string `env:"URI" envDefault:"mongodb://mongo:27017"`
	NotesDB string `env:"NOTES_DB" envDefault:"notes"`
}

type Redis struct {
	Addr     string `env:"ADDR" envDefault:"redis:6379"`
	Password string `env:"PASSWORD"`
	DB       int    `env:"DB" envDefault:"0"`
}

type Nats struct {
	URL string `env:"URL" envDefault:"nats://nats:4222"`
}

type Log struct {
	Level  string `env:"LEVEL"`
	Format string `env:"FORMAT"`
}

func Load[T any](prefix string) (T, error) {
	opts := env.Options{
		Prefix: prefix,
	}
	return env.ParseAsWithOptions[T](opts)
}
