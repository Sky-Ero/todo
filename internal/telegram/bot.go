package telegram

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/google/uuid"
)

//go:generate go tool mockgen -source=bot.go -destination=mock_bot_test.go -package=telegram

type redeemer interface {
	Redeem(ctx context.Context, token string) (uuid.UUID, error)
}

type binder interface {
	Link(ctx context.Context, userID uuid.UUID, chatID int64) error
}

const greeting = "Привет! Я бот ToDo и напоминаю о дедлайнах задач.\n\n" +
	"Чтобы я знал, кому писать, привяжи аккаунт: запроси ссылку привязки в приложении и открой её здесь."

type Bot struct {
	api    *bot.Bot
	tokens redeemer
	links  binder
	log    *slog.Logger
}

func NewBot(token string, tokens redeemer, links binder, log *slog.Logger) (*Bot, error) {
	b := &Bot{tokens: tokens, links: links, log: log}

	api, err := bot.New(token, bot.WithDefaultHandler(b.handleDefault))
	if err != nil {
		return nil, err
	}
	api.RegisterHandler(bot.HandlerTypeMessageText, "/start", bot.MatchTypePrefix, b.handleStart)

	b.api = api
	return b, nil
}

// Run starts long polling and blocks until ctx is cancelled.
func (b *Bot) Run(ctx context.Context) error {
	b.api.Start(ctx)
	return nil
}

func (b *Bot) Notify(ctx context.Context, chatID int64, text string) error {
	_, err := b.api.SendMessage(ctx, &bot.SendMessageParams{ChatID: chatID, Text: text})
	return err
}

func (b *Bot) handleStart(ctx context.Context, _ *bot.Bot, update *models.Update) {
	if update.Message == nil {
		return
	}
	b.reply(ctx, update.Message.Chat.ID, b.startReply(ctx, update.Message.Chat.ID, update.Message.Text))
}

// startReply runs the linking logic for a /start message and returns the text
// to send back, keeping Telegram I/O out of the decision.
func (b *Bot) startReply(ctx context.Context, chatID int64, text string) string {
	fields := strings.Fields(text)
	if len(fields) < 2 {
		return greeting
	}

	userID, err := b.tokens.Redeem(ctx, fields[1])
	if err != nil {
		if errors.Is(err, ErrLinkTokenInvalid) {
			return "Ссылка недействительна или истекла. Запроси новую в приложении."
		}
		b.log.Error("failed to redeem link token", "error", err)
		return "Что-то пошло не так, попробуй позже."
	}

	if err := b.links.Link(ctx, userID, chatID); err != nil {
		b.log.Error("failed to save telegram link", "user_id", userID, "error", err)
		return "Что-то пошло не так, попробуй позже."
	}

	return "✅ Готово! Буду напоминать о дедлайнах здесь."
}

func (b *Bot) handleDefault(ctx context.Context, _ *bot.Bot, update *models.Update) {
	if update.Message == nil {
		return
	}
	b.reply(ctx, update.Message.Chat.ID, greeting)
}

func (b *Bot) reply(ctx context.Context, chatID int64, text string) {
	if _, err := b.api.SendMessage(ctx, &bot.SendMessageParams{ChatID: chatID, Text: text}); err != nil {
		b.log.Error("failed to send telegram message", "chat_id", chatID, "error", err)
	}
}
