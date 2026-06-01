package config

import (
	"os"
	"time"
)

type Config struct {
	HTTPConfig     HTTPConfig
	DBConfig       DBConfig
	MongoConfig    MongoConfig
	RedisConfig    RedisConfig
	RabbitMQConfig RabbitMQConfig

	AuthConfig AuthConfig
	LogConfig  LogConfig
}

type HTTPConfig struct {
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

type DBConfig struct {
	DSN string
}

type MongoConfig struct {
	URI string
}

type RedisConfig struct {
	Addr string
}

type RabbitMQConfig struct {
	URL string
}

type AuthConfig struct {
	JWTSecret string
}

type LogConfig struct {
	Level  string
	Format string
}

func Load() *Config {
	return &Config{
		HTTPConfig: HTTPConfig{
			Port:         getEnv("HTTP_PORT", "8080"),
			ReadTimeout:  getEnvDuration("HTTP_READ_TIMEOUT", 5*time.Second),
			WriteTimeout: getEnvDuration("HTTP_WRITE_TIMEOUT", 10*time.Second),
			IdleTimeout:  getEnvDuration("HTTP_IDLE_TIMEOUT", 15*time.Second),
		},
		DBConfig: DBConfig{
			DSN: getEnv("DB_DSN", "postgres://postgres:postgres_password@localhost:5432/todo_db?sslmode=disable"),
		},
		MongoConfig: MongoConfig{
			URI: getEnv("MONGO_URI", "mongodb://localhost:27017"),
		},
		RedisConfig: RedisConfig{
			Addr: getEnv("REDIS_ADDR", "localhost:6379"),
		},
		RabbitMQConfig: RabbitMQConfig{
			URL: getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		},
		AuthConfig: AuthConfig{
			JWTSecret: getEnv("JWT_SECRET", "super_secret_key_change_me"),
		},
		LogConfig: LogConfig{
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

func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	if value, exists := os.LookupEnv(key); exists {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}
