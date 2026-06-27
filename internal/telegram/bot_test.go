package telegram

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
)

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestBot_startReply_noTokenGreets(t *testing.T) {
	ctrl := gomock.NewController(t)
	// bare /start must just greet — no token to redeem, no link to write
	b := &Bot{tokens: NewMockredeemer(ctrl), links: NewMockbinder(ctrl), log: discardLogger()}

	if got := b.startReply(context.Background(), 42, "/start"); got != greeting {
		t.Fatalf("want greeting, got %q", got)
	}
}

func TestBot_startReply_invalidToken(t *testing.T) {
	ctrl := gomock.NewController(t)
	tokens := NewMockredeemer(ctrl)
	tokens.EXPECT().Redeem(gomock.Any(), "bad").Return(uuid.Nil, ErrLinkTokenInvalid)
	// Link must never be called when the token doesn't redeem
	b := &Bot{tokens: tokens, links: NewMockbinder(ctrl), log: discardLogger()}

	if got := b.startReply(context.Background(), 42, "/start bad"); !strings.Contains(got, "недействительна") {
		t.Fatalf("want invalid-link message, got %q", got)
	}
}

func TestBot_startReply_redeemError(t *testing.T) {
	ctrl := gomock.NewController(t)
	tokens := NewMockredeemer(ctrl)
	tokens.EXPECT().Redeem(gomock.Any(), "x").Return(uuid.Nil, errors.New("redis down"))
	b := &Bot{tokens: tokens, links: NewMockbinder(ctrl), log: discardLogger()}

	if got := b.startReply(context.Background(), 42, "/start x"); !strings.Contains(got, "Что-то пошло не так") {
		t.Fatalf("want generic error message, got %q", got)
	}
}

func TestBot_startReply_links(t *testing.T) {
	ctrl := gomock.NewController(t)
	user := uuid.New()
	tokens := NewMockredeemer(ctrl)
	tokens.EXPECT().Redeem(gomock.Any(), "good").Return(user, nil)
	links := NewMockbinder(ctrl)
	links.EXPECT().Link(gomock.Any(), user, int64(42)).Return(nil)
	b := &Bot{tokens: tokens, links: links, log: discardLogger()}

	if got := b.startReply(context.Background(), 42, "/start good"); !strings.Contains(got, "Готово") {
		t.Fatalf("want success message, got %q", got)
	}
}

func TestBot_startReply_linkError(t *testing.T) {
	ctrl := gomock.NewController(t)
	user := uuid.New()
	tokens := NewMockredeemer(ctrl)
	tokens.EXPECT().Redeem(gomock.Any(), "good").Return(user, nil)
	links := NewMockbinder(ctrl)
	links.EXPECT().Link(gomock.Any(), user, int64(42)).Return(errors.New("pg down"))
	b := &Bot{tokens: tokens, links: links, log: discardLogger()}

	if got := b.startReply(context.Background(), 42, "/start good"); !strings.Contains(got, "Что-то пошло не так") {
		t.Fatalf("want generic error message, got %q", got)
	}
}
