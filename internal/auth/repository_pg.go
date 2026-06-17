package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type pgRepo struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *pgRepo {
	return &pgRepo{db: db}
}

func (r *pgRepo) Create(ctx context.Context, user *User) error {

	query := `INSERT INTO credentials (email, name, password_hash, created_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id`

	var userID uuid.UUID
	err := r.db.QueryRow(ctx, query, user.Email, user.Name, user.PasswordHash, user.CreatedAt).Scan(&userID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrEmailExists
		}
		return err
	}

	user.ID = userID
	return nil
}

func (r *pgRepo) GetByID(ctx context.Context, id uuid.UUID) (*User, error) {
	query := `SELECT id, email, name, password_hash, is_admin, created_at
		FROM credentials
		WHERE id = $1`

	rows, err := r.db.Query(ctx, query, id)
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

func (r *pgRepo) GetByEmail(ctx context.Context, email string) (*User, error) {

	query := `SELECT id, email, name, password_hash, is_admin, created_at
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

func (r *pgRepo) Save(ctx context.Context, userID uuid.UUID, token string, expiresAt time.Time) error {
	query := `INSERT INTO refresh_tokens (user_id, token, expires_at)
		VALUES ($1, $2, $3)`

	_, err := r.db.Exec(ctx, query, userID, token, expiresAt)
	return err
}

func (r *pgRepo) GetOwner(ctx context.Context, token string) (uuid.UUID, time.Time, error) {
	var userID uuid.UUID
	var expiresAt time.Time

	err := r.db.QueryRow(ctx,
		`SELECT user_id, expires_at FROM refresh_tokens WHERE token = $1`,
		token,
	).Scan(&userID, &expiresAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, time.Time{}, fmt.Errorf("refresh token not found: %w", ErrSessionNotFound)
	}

	if err != nil {
		return uuid.Nil, time.Time{}, fmt.Errorf("getting refresh token owner: %w", err)
	}

	return userID, expiresAt, nil
}

func (r *pgRepo) Delete(ctx context.Context, token string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM refresh_tokens WHERE token = $1`, token)
	return err
}

func (r *pgRepo) DeleteByUserID(ctx context.Context, userID uuid.UUID) error {
	_, err := r.db.Exec(ctx, `DELETE FROM refresh_tokens WHERE user_id = $1`, userID)
	return err
}
