package postgres

import (
	"context"
	"todo-service/internal/config"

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

	pool, err := pgxpool.NewWithConfig(context.Background(), pgxConfig)
	if err != nil {
		return nil, err
	}

	return &Postgres{pool: pool}, nil
}

func (p *Postgres) Close() {
	p.pool.Close()
}

func (p *Postgres) Ping() error {
	return p.pool.Ping(context.Background())
}
