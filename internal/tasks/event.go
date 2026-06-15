package tasks

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"
	"todo-service/internal/platform/logger"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go/jetstream"
)

const streamName = "TASKS"

type EventType string

const (
	EventTaskCreated       EventType = "tasks.created"
	EventTaskStatusChanged EventType = "tasks.status_changed"
	EventTaskDeleted       EventType = "tasks.deleted"
)

func (e EventType) String() string {
	return string(e)
}

type TaskEventPayload struct {
	Title       string     `json:"title,omitempty"`
	Status      string     `json:"status,omitempty"`
	Description string     `json:"description,omitempty"`
	Deadline    *time.Time `json:"deadline,omitempty"`
}

type TaskEvent struct {
	ID        uuid.UUID        `json:"id"`
	EventType EventType        `json:"event_type"`
	TaskID    int64            `json:"task_id"`
	UserID    uuid.UUID        `json:"user_id"`
	Timestamp time.Time        `json:"timestamp"`
	Payload   TaskEventPayload `json:"payload"`
}

type eventPublisher struct {
	js jetstream.JetStream
}

func (p *eventPublisher) Publish(ctx context.Context, event TaskEvent) error {
	subject := event.EventType.String()
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}

	logger.Debug(ctx, "publishing event", "subject", subject, "event_id", event.ID, "task_id", event.TaskID)
	_, err = p.js.Publish(ctx, subject, data)
	if err != nil {
		return err
	}

	return nil
}

func NewEventPublisher(js jetstream.JetStream) *eventPublisher {
	cfg := jetstream.StreamConfig{
		Name:     streamName,
		Subjects: []string{"tasks.*"},   // маска топиков для отслеживания
		Storage:  jetstream.FileStorage, // Храним на диске (FileStorage) или в ОЗУ (MemoryStorage)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	stream, err := js.CreateOrUpdateStream(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}

	logger.Info(ctx, "NATS JetStream stream created or updated", "stream_name", stream.CachedInfo().Config)

	return &eventPublisher{js: js}
}

func (p *eventPublisher) Ping() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	stream, err := p.js.Stream(ctx, streamName)

	if err != nil {
		if errors.Is(err, jetstream.ErrStreamNotFound) {
			return fmt.Errorf("stream '%s' not found on the server", streamName)
		}
		return fmt.Errorf("failed to contact stream '%s': %w", streamName, err)
	}

	_, err = stream.Info(ctx)
	if err != nil {
		return fmt.Errorf("stream '%s' exists, but failed to retrieve info: %w", streamName, err)
	}

	return nil
}
