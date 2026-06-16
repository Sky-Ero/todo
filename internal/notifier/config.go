package notifier

import "todo-service/internal/platform/config"

type Config struct {
	NATS config.Nats `envPrefix:"NATS_"`
	Log  config.Log  `envPrefix:"LOG_"`
	HTTP config.HTTP `envPrefix:"HTTP_"`
}
