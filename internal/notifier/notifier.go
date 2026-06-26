package notifier

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"todo-service/internal/platform/metrics"
	"todo-service/internal/platform/nats"
	"todo-service/internal/tasks"

	"github.com/nats-io/nats.go/jetstream"
)

type Notifier struct {
	logger *slog.Logger
	js     *nats.JetStream
}

func NewNotifier(logger *slog.Logger, js *nats.JetStream) *Notifier {
	return &Notifier{
		logger: logger,
		js:     js,
	}
}

func (n *Notifier) callback(msg jetstream.Msg) {
	var event tasks.TaskEvent
	if err := json.Unmarshal(msg.Data(), &event); err != nil {
		n.logger.Error("Failed to unmarshal task message", slog.String("error", err.Error()))
		metrics.NATSConsumed(err)
		return
	}

	switch msg.Subject() {
	case tasks.EventTaskDeadlineApproaching.String():
		n.logger.Info("ATTENTION! Deadline is approaching! Task: ", slog.String("task_id", event.ID.String()))
	case tasks.EventTaskStatusChanged.String():
		n.logger.Info("User " + event.UserID.String() + " has changed status of task " + event.ID.String() + " to " + event.Payload.Status)
	}

	metrics.NATSConsumed(nil)
	metrics.NATSProcessingLag(time.Since(event.Timestamp))
	msg.Ack()
}

func (n *Notifier) Start(ctx context.Context) error {
	const streamName = tasks.StreamName
	const consumerName = "tasks-notifier"

	jsCtx, err := n.js.Subscribe(ctx,
		n.logger,
		streamName,
		consumerName,
		tasks.SubjectAll,
		n.callback)
	if err != nil {
		return fmt.Errorf("failed to subscribe to jetstream: %w", err)
	}

	defer jsCtx.Stop()

	<-ctx.Done()
	return nil
}
