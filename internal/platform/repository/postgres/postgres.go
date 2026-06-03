package postgres

import (
	"context"
	"time"
	"todo-service/internal/platform/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Postgres struct {
	pool *pgxpool.Pool
}

func New(config *config.Postgres) (*Postgres, error) {

	pgxConfig, err := pgxpool.ParseConfig(config.DSN)
	if err != nil {
		return nil, err
	}

	pgxConfig.MaxConns = int32(config.MaxOpenConns)
	pgxConfig.MinConns = int32(config.MaxIdleConns)
	pgxConfig.MaxConnLifetime = config.ConnMaxLifetime

	// Just in case the database is not available, we don't want to wait indefinitely
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, pgxConfig)
	if err != nil {
		return nil, err
	}

	return &Postgres{pool: pool}, nil
}

func (p *Postgres) Close() {
	p.pool.Close()
}

func (p *Postgres) Ping() error {
	// Same waiting logic as in New
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return p.pool.Ping(ctx)
}

func (p *Postgres) Pool() *pgxpool.Pool {
	return p.pool
}
