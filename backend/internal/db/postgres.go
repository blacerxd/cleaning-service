package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPostgres(ctx context.Context, connect string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, connect)
	if err != nil {
		return nil, err
	}
	ping := pool.Ping(ctx)
	if ping != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping postgres: %w", ping)
	}

	return pool, nil
}
