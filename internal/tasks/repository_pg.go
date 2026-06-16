package tasks

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"todo-service/internal/platform/logger"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type pgTaskRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *pgTaskRepository {
	return &pgTaskRepository{db: db}
}

func (r *pgTaskRepository) GetByID(ctx context.Context, id int64) (Task, error) {
	query := `SELECT id, user_id, title, description, status, deadline, created_at, updated_at FROM tasks WHERE id = $1`
	rows, err := r.db.Query(ctx, query, id)
	if err != nil {
		return Task{}, err
	}
	defer rows.Close()

	task, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[Task])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Task{}, ErrTaskNotFound
		}
		return Task{}, err
	}
	return task, nil
}

func (r *pgTaskRepository) List(ctx context.Context, f TaskFilter, p Page) ([]Task, int, error) {
	where := []string{"user_id = $1"}
	args := []any{f.UserID}
	n := 2
	if f.Status != nil {
		where = append(where, fmt.Sprintf("status = $%d", n))
		args = append(args, *f.Status)
		n++
	}
	if f.Search != "" {
		where = append(where, fmt.Sprintf("title ILIKE $%d", n))
		args = append(args, "%"+f.Search+"%")
		n++
	}
	whereClause := strings.Join(where, " AND ")

	var total int
	if err := r.db.QueryRow(ctx,
		"SELECT count(*) FROM tasks WHERE "+whereClause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	listQuery := fmt.Sprintf(
		`SELECT id, user_id, title, description, status, deadline, created_at, updated_at
         FROM tasks WHERE %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		whereClause, n, n+1)
	args = append(args, p.Limit, p.Offset)

	rows, err := r.db.Query(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	tasks, err := pgx.CollectRows(rows, pgx.RowToStructByName[Task])
	if err != nil {
		return nil, 0, err
	}
	return tasks, total, nil
}

func (r *pgTaskRepository) Create(ctx context.Context, task Task) (Task, error) {
	query := `
		INSERT INTO tasks (user_id, title, description, status, deadline, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`
	err := r.db.QueryRow(
		ctx,
		query,
		task.UserID,
		task.Title,
		task.Description,
		task.Status,
		task.Deadline,
		task.CreatedAt,
		task.UpdatedAt,
	).Scan(&task.ID)

	if err != nil {
		return Task{}, err
	}
	return task, nil
}

func (r *pgTaskRepository) Update(ctx context.Context, task Task) (Task, error) {
	query := `
		UPDATE tasks
		SET title = $1, description = $2, status = $3, deadline = $4, updated_at = $5
		WHERE id = $6 AND user_id = $7
	`
	cmdTag, err := r.db.Exec(
		ctx,
		query,
		task.Title,
		task.Description,
		task.Status,
		task.Deadline,
		task.UpdatedAt,
		task.ID,
		task.UserID,
	)

	if err != nil {
		return Task{}, err
	}

	if cmdTag.RowsAffected() == 0 {
		return Task{}, ErrTaskNotFound
	}

	return task, nil
}

func (r *pgTaskRepository) Delete(ctx context.Context, id int64) error {
	cmdTag, err := r.db.Exec(ctx, "DELETE FROM tasks WHERE id = $1", id)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return ErrTaskNotFound
	}
	return nil
}

func (r *pgTaskRepository) GetActiveTasksWithinDeadline(ctx context.Context, now time.Time, within time.Duration) ([]Task, error) {
	query := `
		SELECT id, user_id, title, description, status, deadline, created_at, updated_at
		FROM tasks
		WHERE deadline <= $1 AND deadline_notified = false AND status = ANY($2)
	`
	logger.Info(ctx, "getting tasks with deadline", "deadline >= ", now.Add(within))
	rows, err := r.db.Query(ctx, query, now.Add(within), []TaskStatus{StatusInProgress})
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks, err := pgx.CollectRows(rows, pgx.RowToStructByName[Task])
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

func (r *pgTaskRepository) UpdateDeadlineNotified(ctx context.Context, ids ...int64) error {
	if len(ids) == 0 {
		return nil
	}

	query := `
		UPDATE tasks
		SET deadline_notified = true
		WHERE id = ANY($1) AND deadline_notified = false
	`

	cmdTag, err := r.db.Exec(ctx, query, ids)
	if err != nil {
		return err
	}

	logger.Info(ctx, "", "tasks_marked_as_deadline_notified", cmdTag.RowsAffected())

	return nil
}
