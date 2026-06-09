package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	HTTP     HTTP
	Postgres Postgres
	Mongo    Mongo
	Redis    Redis
	Cache    Cache
	RabbitMQ RabbitMQ

	Auth Auth
	Log  Log
}

type HTTP struct {
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

type Postgres struct {
	DSN             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

type Mongo struct {
	URI     string
	NotesDB string
}

type Redis struct {
	Addr     string
	Password string
	DB       int
}

type Cache struct {
	TTL time.Duration
}

type RabbitMQ struct {
	URL string
}

type Auth struct {
	JWTSecret     string
	JWTExpiration time.Duration
}

type Log struct {
	Level  string
	Format string
}

func Load() *Config {
	return &Config{
		HTTP: HTTP{
			Port:         getEnv("HTTP_PORT", "8080"),
			ReadTimeout:  getEnvDuration("HTTP_READ_TIMEOUT", 5*time.Second),
			WriteTimeout: getEnvDuration("HTTP_WRITE_TIMEOUT", 10*time.Second),
			IdleTimeout:  getEnvDuration("HTTP_IDLE_TIMEOUT", 15*time.Second),
		},
		Postgres: Postgres{
			DSN:             getEnv("POSTGRES_DSN", "postgres://postgres:password@localhost:5432/todo_db?sslmode=disable"),
			MaxOpenConns:    getEnvInt("POSTGRES_MAX_OPEN_CONNS", 25),
			MaxIdleConns:    getEnvInt("POSTGRES_MAX_IDLE_CONNS", 25),
			ConnMaxLifetime: getEnvDuration("POSTGRES_CONN_MAX_LIFETIME", 5*time.Minute),
		},
		Mongo: Mongo{
			URI:     getEnv("MONGO_URI", "mongodb://localhost:27017"),
			NotesDB: getEnv("MONGO_NOTES_DB", "notes"),
		},
		Redis: Redis{
			Addr:     getEnv("REDIS_ADDR", "todo_redis:6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvInt("REDIS_DB", 0),
		},
		Cache: Cache{
			TTL: getEnvDuration("CACHE_TTL", 5*time.Minute),
		},
		RabbitMQ: RabbitMQ{
			URL: getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		},
		Auth: Auth{
			JWTSecret:     getEnv("JWT_SECRET", "super_secret_key_change_me"),
			JWTExpiration: getEnvDuration("JWT_EXPIRATION", 3600*time.Second),
		},
		Log: Log{
			Level:  getEnv("LOG_LEVEL", "info"),
			Format: getEnv("LOG_FORMAT", "json"),
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	if value, exists := os.LookupEnv(key); exists {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}
