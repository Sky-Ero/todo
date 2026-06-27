package telegram

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// Link binds a user to a chat, overwriting any previous binding for that user.
func (r *Repository) Link(ctx context.Context, userID uuid.UUID, chatID int64) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO telegram_links (user_id, chat_id)
		 VALUES ($1, $2)
		 ON CONFLICT (user_id) DO UPDATE SET chat_id = EXCLUDED.chat_id, linked_at = now()`,
		userID, chatID)
	return err
}

func (r *Repository) ChatID(ctx context.Context, userID uuid.UUID) (int64, bool, error) {
	var chatID int64
	err := r.db.QueryRow(ctx, `SELECT chat_id FROM telegram_links WHERE user_id = $1`, userID).Scan(&chatID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return chatID, true, nil
}
