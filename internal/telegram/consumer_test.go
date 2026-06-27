package telegram

import (
	"context"
	"errors"
	"strings"
	"testing"

	"todo-service/internal/tasks"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
)

func deadlineEvent(user uuid.UUID) tasks.TaskEvent {
	return tasks.TaskEvent{
		UserID:    user,
		EventType: tasks.EventTaskDeadlineApproaching,
		Payload:   tasks.TaskEventPayload{Title: "buy milk"},
	}
}

func TestConsumer_deliver_notLinkedAcks(t *testing.T) {
	ctrl := gomock.NewController(t)
	links := NewMockchatResolver(ctrl)
	links.EXPECT().ChatID(gomock.Any(), gomock.Any()).Return(int64(0), false, nil)
	// not linked → nothing to send, but still ack so it isn't redelivered forever
	c := &Consumer{links: links, bot: NewMocksender(ctrl), log: discardLogger()}

	if !c.deliver(context.Background(), deadlineEvent(uuid.New())) {
		t.Fatal("want deliver=true (ack) for unlinked user")
	}
}

func TestConsumer_deliver_resolveErrorRetries(t *testing.T) {
	ctrl := gomock.NewController(t)
	links := NewMockchatResolver(ctrl)
	links.EXPECT().ChatID(gomock.Any(), gomock.Any()).Return(int64(0), false, errors.New("pg down"))
	c := &Consumer{links: links, bot: NewMocksender(ctrl), log: discardLogger()}

	if c.deliver(context.Background(), deadlineEvent(uuid.New())) {
		t.Fatal("want deliver=false (no ack) on resolve error")
	}
}

func TestConsumer_deliver_sends(t *testing.T) {
	ctrl := gomock.NewController(t)
	user := uuid.New()
	links := NewMockchatResolver(ctrl)
	links.EXPECT().ChatID(gomock.Any(), user).Return(int64(99), true, nil)
	sender := NewMocksender(ctrl)
	sender.EXPECT().Notify(gomock.Any(), int64(99), gomock.Any()).Return(nil)
	c := &Consumer{links: links, bot: sender, log: discardLogger()}

	if !c.deliver(context.Background(), deadlineEvent(user)) {
		t.Fatal("want deliver=true after successful send")
	}
}

func TestConsumer_deliver_notifyErrorRetries(t *testing.T) {
	ctrl := gomock.NewController(t)
	user := uuid.New()
	links := NewMockchatResolver(ctrl)
	links.EXPECT().ChatID(gomock.Any(), user).Return(int64(99), true, nil)
	sender := NewMocksender(ctrl)
	sender.EXPECT().Notify(gomock.Any(), int64(99), gomock.Any()).Return(errors.New("tg down"))
	c := &Consumer{links: links, bot: sender, log: discardLogger()}

	if c.deliver(context.Background(), deadlineEvent(user)) {
		t.Fatal("want deliver=false (no ack) on send error")
	}
}

func TestConsumer_deliver_unknownEventAcksWithoutSend(t *testing.T) {
	ctrl := gomock.NewController(t)
	user := uuid.New()
	links := NewMockchatResolver(ctrl)
	links.EXPECT().ChatID(gomock.Any(), user).Return(int64(99), true, nil)
	// linked, but an event type we don't notify on → ack, no Notify
	c := &Consumer{links: links, bot: NewMocksender(ctrl), log: discardLogger()}

	event := tasks.TaskEvent{UserID: user, EventType: "tasks.created"}
	if !c.deliver(context.Background(), event) {
		t.Fatal("want deliver=true for unknown event")
	}
}

func TestFormatEvent(t *testing.T) {
	tests := []struct {
		name      string
		event     tasks.TaskEvent
		wantEmpty bool
		wantSub   string
	}{
		{
			name: "deadline approaching",
			event: tasks.TaskEvent{
				EventType: tasks.EventTaskDeadlineApproaching,
				Payload:   tasks.TaskEventPayload{Title: "buy milk"},
			},
			wantSub: "buy milk",
		},
		{
			name: "status changed",
			event: tasks.TaskEvent{
				EventType: tasks.EventTaskStatusChanged,
				Payload:   tasks.TaskEventPayload{Title: "buy milk", Status: "done"},
			},
			wantSub: "done",
		},
		{
			name:      "unknown event yields no message",
			event:     tasks.TaskEvent{EventType: "tasks.something_else"},
			wantEmpty: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatEvent(tt.event)
			if tt.wantEmpty {
				if got != "" {
					t.Fatalf("want empty message, got %q", got)
				}
				return
			}
			if got == "" {
				t.Fatal("want a message, got empty")
			}
			if !strings.Contains(got, tt.wantSub) {
				t.Fatalf("message %q does not contain %q", got, tt.wantSub)
			}
		})
	}
}
