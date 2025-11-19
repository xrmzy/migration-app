package database

import (
	"context"
	"fmt"
	"migration-data/pkg/xlogger"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func ConnectDB(connString string) (*pgxpool.Pool, error) {
	log := xlogger.Logger
	config, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, fmt.Errorf("failed parse config DB: %w", err)
	}

	config.MaxConns = 50
	config.MinConns = 5
	config.MaxConnLifetime = 1 * time.Hour
	config.MaxConnIdleTime = 30 * time.Minute

	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return nil, fmt.Errorf("failed create connection pool: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed ping database: %w", err)
	}

	log.Info().Msg("successfully connected to database!")
	return pool, nil
}
