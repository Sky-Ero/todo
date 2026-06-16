package notifier

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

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
	if msg.Subject() == tasks.EventTaskDeadlineApproaching.String() {
		taskMsg := tasks.TaskEvent{}
		if err := json.Unmarshal(msg.Data(), &taskMsg); err != nil {
			n.logger.Error("Failed to unmarshal task message", slog.String("error", err.Error()))
			return
		}
		n.logger.Info("ATTENTION! Deadline is approaching! Task: ", slog.String("task_id", taskMsg.ID.String()))
	}
	if msg.Subject() == tasks.EventTaskStatusChanged.String() {
		taskMsg := tasks.TaskEvent{}
		if err := json.Unmarshal(msg.Data(), &taskMsg); err != nil {
			n.logger.Error("Failed to unmarshal task message", slog.String("error", err.Error()))
			return
		}
		n.logger.Info("User " + taskMsg.UserID.String() + " has changed status of task " + taskMsg.ID.String() + " to " + taskMsg.Payload.Status)
	}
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
