package telegram

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"todo-service/internal/platform/metrics"
	"todo-service/internal/platform/nats"
	"todo-service/internal/tasks"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go/jetstream"
)

//go:generate go tool mockgen -source=consumer.go -destination=mock_consumer_test.go -package=telegram

type chatResolver interface {
	ChatID(ctx context.Context, userID uuid.UUID) (int64, bool, error)
}

type sender interface {
	Notify(ctx context.Context, chatID int64, text string) error
}

type Consumer struct {
	js    *nats.JetStream
	links chatResolver
	bot   sender
	log   *slog.Logger
}

func NewConsumer(js *nats.JetStream, links chatResolver, bot sender, log *slog.Logger) *Consumer {
	return &Consumer{js: js, links: links, bot: bot, log: log}
}

func (c *Consumer) Start(ctx context.Context) error {
	// Its own durable, so it fans out from the same stream alongside notifier.
	jsCtx, err := c.js.Subscribe(ctx, c.log, tasks.StreamName, "tasks-telegram", tasks.SubjectAll, c.handle)
	if err != nil {
		return fmt.Errorf("failed to subscribe to jetstream: %w", err)
	}
	defer jsCtx.Stop()

	<-ctx.Done()
	return nil
}

func (c *Consumer) handle(msg jetstream.Msg) {
	var event tasks.TaskEvent
	if err := json.Unmarshal(msg.Data(), &event); err != nil {
		c.log.Error("failed to unmarshal task event", slog.String("error", err.Error()))
		metrics.NATSConsumed(err)
		return
	}

	if c.deliver(context.Background(), event) {
		msg.Ack()
	}
}

// deliver resolves the target chat and pushes a notification. It returns whether
// the message can be acked: true once handled or safely skipped, false on a
// transient failure that should be redelivered.
func (c *Consumer) deliver(ctx context.Context, event tasks.TaskEvent) bool {
	chatID, ok, err := c.links.ChatID(ctx, event.UserID)
	if err != nil {
		c.log.Error("failed to resolve chat id", "user_id", event.UserID, "error", err)
		metrics.NATSConsumed(err)
		return false
	}
	metrics.NATSConsumed(nil)

	text := formatEvent(event)
	if !ok || text == "" {
		// user not linked or event we don't notify on — nothing to deliver
		return true
	}

	if err := c.bot.Notify(ctx, chatID, text); err != nil {
		c.log.Error("failed to send telegram notification", "chat_id", chatID, "error", err)
		metrics.TelegramSent(err)
		return false
	}
	metrics.TelegramSent(nil)
	return true
}

func formatEvent(e tasks.TaskEvent) string {
	switch e.EventType {
	case tasks.EventTaskDeadlineApproaching:
		return "Скоро дедлайн: «" + e.Payload.Title + "»"
	case tasks.EventTaskStatusChanged:
		return "Статус задачи «" + e.Payload.Title + "» изменён на " + e.Payload.Status
	default:
		return ""
	}
}
