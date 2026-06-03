package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type pgRepo struct {
	db *pgxpool.Pool
}

func NewCredRepository(db *pgxpool.Pool) CredRepository {
	return &pgRepo{db: db}
}

func NewTokenRepository(db *pgxpool.Pool) TokenRepository {
	return &pgRepo{db: db}
}

func (r *pgRepo) CreateUser(ctx context.Context, user *User) error {

	query := `INSERT INTO credentials (email, name, password_hash, created_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id`

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var userID int64
	err = tx.QueryRow(ctx, query, user.Email, user.Name, user.PasswordHash, user.CreatedAt).Scan(&userID)

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return ErrEmailExists
	}

	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *pgRepo) GetUserByEmail(ctx context.Context, email string) (*User, error) {

	query := `SELECT id, email, name, password_hash, created_at
		FROM credentials
		WHERE email = $1`

	rows, err := r.db.Query(ctx, query, email)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	user, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[User])

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrUserNotFound
	}

	return &user, err
}

func (r *pgRepo) SaveRefreshToken(ctx context.Context, userID int64, token string, expiresAt time.Time) error {
	query := `INSERT INTO refresh_tokens (user_id, token, expires_at)
		VALUES ($1, $2, $3)`

	_, err := r.db.Exec(ctx, query, userID, token, expiresAt)
	return err
}

func (r *pgRepo) GetRefreshTokenOwner(ctx context.Context, token string) (int64, time.Time, error) {
	var userID int64
	var expiresAt time.Time

	err := r.db.QueryRow(ctx,
		`SELECT user_id, expires_at FROM refresh_tokens WHERE token = $1`,
		token,
	).Scan(&userID, &expiresAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return 0, time.Time{}, fmt.Errorf("refresh token not found: %w", ErrSessionNotFound)
	}

	if err != nil {
		return 0, time.Time{}, fmt.Errorf("getting refresh token owner: %w", err)
	}

	return userID, expiresAt, nil
}

func (r *pgRepo) DeleteRefreshToken(ctx context.Context, token string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM refresh_tokens WHERE token = $1`, token)
	return err
}

func (r *pgRepo) DeleteRefreshTokensByUserID(ctx context.Context, userID int64) error {
	_, err := r.db.Exec(ctx, `DELETE FROM refresh_tokens WHERE user_id = $1`, userID)
	return err
}
